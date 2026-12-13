// Package store holds the SQL of the apartments.
package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// Apartments runs the apartment queries.
type Apartments struct {
	db *database.DB
}

// NewApartments creates the apartment store.
func NewApartments(db *database.DB) *Apartments {
	return &Apartments{db: db}
}

// TenantApartment is an apartment with its association.
type TenantApartment struct {
	Apartment apartments.Apartment
	Hoa       hoa.HomeownersAssociation
}

// ListUserApartments lists the apartments of a user with their associations,
// by number.
func (s *Apartments) ListUserApartments(ctx context.Context, userID string) ([]TenantApartment, error) {
	rows, err := New(s.db.Reader(ctx)).ListUserApartments(ctx, &userID)
	if err != nil {
		return nil, err
	}
	tenant := make([]TenantApartment, len(rows))
	for i, row := range rows {
		tenant[i] = toTenant(row)
	}
	return tenant, nil
}

// FindOwnedApartment returns the apartment when it belongs to the user, or
// nil when it does not exist or is not theirs.
func (s *Apartments) FindOwnedApartment(ctx context.Context, apartmentID, userID string) (*TenantApartment, error) {
	row, err := New(s.db.Reader(ctx)).FindOwnedApartment(ctx, FindOwnedApartmentParams{ID: apartmentID, UserID: &userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	tenant := toTenant(ListUserApartmentsRow(row))
	return &tenant, nil
}

// ListUserApartmentOptions lists the user's own apartments as needed to
// choose one and name it, by address, number and id.
func (s *Apartments) ListUserApartmentOptions(ctx context.Context, userID string) ([]apartments.ApartmentOption, error) {
	rows, err := New(s.db.Reader(ctx)).ListUserApartmentOptions(ctx, &userID)
	if err != nil {
		return nil, err
	}
	options := make([]apartments.ApartmentOption, len(rows))
	for i, row := range rows {
		options[i] = apartments.ApartmentOption{
			ID: row.ID, Address: row.Address, Building: row.Building,
			Number: row.Number, Owner: row.Owner, HoaName: row.HoaName,
		}
	}
	return options, nil
}

// ListUserChargeNotifications lists the charge notifications of every
// apartment of the user, in apartment order and line order.
func (s *Apartments) ListUserChargeNotifications(ctx context.Context, userID string) ([]charges.Notification, error) {
	rows, err := New(s.db.Reader(ctx)).ListUserChargeNotifications(ctx, &userID)
	if err != nil {
		return nil, err
	}
	notifications := make([]charges.Notification, len(rows))
	for i, row := range rows {
		notifications[i] = charges.Notification{
			ID: row.ID, LineNo: int(row.LineNo), ApartmentID: row.ApartmentId,
			Description: row.Description, Quantity: row.Quantity, Unit: row.Unit,
			UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return notifications, nil
}

func toTenant(row ListUserApartmentsRow) TenantApartment {
	return TenantApartment{
		Apartment: apartments.Apartment{
			ID: row.AptID, ExternalOwnerID: row.AptExternalOwnerID, ExternalApartmentID: row.AptExternalApartmentID,
			Owner: row.AptOwner, Email: row.AptEmail, Address: row.AptAddress, Building: row.AptBuilding,
			Number: row.AptNumber, PostalCode: row.AptPostalCode, City: row.AptCity,
			ShareNumerator: row.AptShareNumerator, ShareDenominator: row.AptShareDenominator, ShareRatio: row.AptShareRatio,
			ValidFrom: row.AptValidFrom, ValidTo: row.AptValidTo, IsActive: row.AptIsActive,
			HomeownersAssociationID: row.AptHoaID, UserID: row.AptUserID,
			CreatedAt: row.AptCreatedAt, UpdatedAt: row.AptUpdatedAt,
		},
		Hoa: hoa.HomeownersAssociation{
			ID: row.HoaID, ExternalID: row.HoaExternalID, Name: row.HoaName,
			Header: row.HoaHeader, Footer: row.HoaFooter,
			ApartmentsDataDate: row.HoaApartmentsDataDate, ChargesDataDate: row.HoaChargesDataDate,
			NotificationsDataDate: row.HoaNotificationsDataDate,
			CreatedAt:             row.HoaCreatedAt, UpdatedAt: row.HoaUpdatedAt,
		},
	}
}
