package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
)

// AdminListFilter is the filter of the admin apartment list. Search holding
// is the parsed text (see apartments.BuildSearch); Mode is 0 for no search,
// 1 for the plain text and 2 for the "building/number" form.
type AdminListFilter struct {
	HoaID        string
	Search       apartments.Search
	ActiveOnly   bool
	AssignableTo string
	Sort         string
	Order        string
}

// AdminApartment is an apartment with its association and assigned user.
type AdminApartment struct {
	Apartment apartments.Apartment
	Hoa       hoa.HomeownersAssociation
	User      *apartments.AssignedUserDto
}

// ListAdminApartments lists the apartments matching the admin filter, with the total count.
func (s *Apartments) ListAdminApartments(ctx context.Context, filter AdminListFilter, limit, offset int64) ([]apartments.Apartment, int64, error) {
	params := adminParams(filter, limit, offset)
	q := New(s.db.Reader(ctx))
	rows, err := q.ListAdminApartments(ctx, params)
	if err != nil {
		return nil, 0, err
	}
	total, err := q.CountAdminApartments(ctx, countParams(params))
	if err != nil {
		return nil, 0, err
	}
	list := make([]apartments.Apartment, len(rows))
	for i, row := range rows {
		list[i] = apartments.Apartment{
			ID: row.ID, ExternalOwnerID: row.ExternalOwnerId, ExternalApartmentID: row.ExternalApartmentId,
			Owner: row.Owner, Email: row.Email, Address: row.Address, Building: row.Building,
			Number: row.Number, PostalCode: row.PostalCode, City: row.City,
			ShareRatio: row.ShareRatio, IsActive: row.IsActive,
		}
	}
	return list, total, nil
}

// FindHoaNotice returns the association with its notice header and footer, or
// nil when there is none.
func (s *Apartments) FindHoaNotice(ctx context.Context, hoaID string) (*hoa.HomeownersAssociation, error) {
	row, err := New(s.db.Reader(ctx)).FindHoaNoticeByID(ctx, hoaID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	found := hoa.HomeownersAssociation{
		ID: row.ID, ExternalID: row.ExternalId, Name: row.Name, Header: row.Header, Footer: row.Footer,
	}
	return &found, nil
}

// FindAdminApartment returns an apartment with its association and assigned
// user, or nil when there is none.
func (s *Apartments) FindAdminApartment(ctx context.Context, apartmentID string) (*AdminApartment, error) {
	row, err := New(s.db.Writer()).FindAdminApartment(ctx, apartmentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	detail := &AdminApartment{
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
		},
	}
	if row.UsrID != nil {
		detail.User = &apartments.AssignedUserDto{ID: *row.UsrID, Name: row.UsrName, Email: ptrValue(row.UsrEmail)}
	}
	return detail, nil
}

// ListApartmentChargeNotifications lists the notification lines of an
// apartment in line order.
func (s *Apartments) ListApartmentChargeNotifications(ctx context.Context, apartmentID string) ([]charges.Notification, error) {
	rows, err := New(s.db.Reader(ctx)).ListApartmentChargeNotifications(ctx, apartmentID)
	if err != nil {
		return nil, err
	}
	list := make([]charges.Notification, len(rows))
	for i, row := range rows {
		list[i] = charges.Notification{
			ID: row.ID, LineNo: int(row.LineNo), ApartmentID: row.ApartmentId,
			Description: row.Description, Quantity: row.Quantity, Unit: row.Unit,
			UnitPrice: row.UnitPrice, TotalAmount: row.TotalAmount,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}
	}
	return list, nil
}

// SetApartmentActive sets the activity of an apartment and returns the new
// state, or nil when there is no such apartment.
func (s *Apartments) SetApartmentActive(ctx context.Context, apartmentID string, isActive bool) (*apartments.SetActiveDto, error) {
	row, err := New(s.db.Writer()).UpdateApartmentActive(ctx, UpdateApartmentActiveParams{
		ID: apartmentID, IsActive: isActive,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	updated := apartments.SetActiveDto{ID: row.ID, IsActive: row.IsActive}
	return &updated, nil
}

func ptrValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
