// Package usecase holds the admin apartment flows.
package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Messages of the results (English; the SPA translates them).
const (
	notFoundMessage     = "Not found"
	invalidMessage      = "Invalid request data"
	listFailedMessage   = "Failed to load apartments"
	detailFailedMessage = "Failed to load the apartment"
	statusFailedMessage = "Failed to change the apartment status"
	unassignedFailed    = "Failed to load unassigned apartments"
)

const moduleApartments = "apartments"

// Apartments is the apartment store.
type Apartments interface {
	ListAdminApartments(ctx context.Context, filter apartmentsstore.AdminListFilter, limit, offset int64) ([]apartments.Apartment, int64, error)
	FindHoaNotice(ctx context.Context, hoaID string) (*hoa.HomeownersAssociation, error)
	FindAdminApartment(ctx context.Context, apartmentID string) (*apartmentsstore.AdminApartment, error)
	ListApartmentChargeNotifications(ctx context.Context, apartmentID string) ([]charges.Notification, error)
	SetApartmentActive(ctx context.Context, apartmentID string, isActive bool) (*apartments.SetActiveDto, error)
	HoaIDsWithUnassigned(ctx context.Context, emails []string, assignable bool, limit, offset int64) ([]string, int64, error)
	ListUnassignedApartments(ctx context.Context, hoaIDs, emails []string, assignable bool) ([]apartmentsstore.UnassignedApartmentRow, error)
	AssignedAddressKeysOf(ctx context.Context, hoaIDs []string) ([]apartmentsstore.AssignedAddressKey, error)
}

// Charges is the charge store.
type Charges interface {
	ListAllApartmentCharges(ctx context.Context, apartmentID string) ([]charges.Charge, error)
	MonthlyChargeSums(ctx context.Context, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error)
}

// Payments is the payment store.
type Payments interface {
	ListAllApartmentPayments(ctx context.Context, apartmentID string) ([]payments.Payment, error)
}

// Users is the account store.
type Users interface {
	ListAllUserEmails(ctx context.Context) ([]string, error)
}

// Settlements loads the settlements of one apartment record for an admin.
type Settlements interface {
	AdminApartmentSettlements(ctx context.Context, apartmentID string, selection settlements.Selection) sharedusecase.Result[settlements.ApartmentSettlementsDTO]
}

// Service runs the admin apartment flows.
type Service struct {
	Apartments  Apartments
	Charges     Charges
	Payments    Payments
	Users       Users
	Settlements Settlements
	Logger      func(module string) *zap.Logger
}

// skipOf is the offset of a page, saturated at the largest int64 so a page
// beyond it reads an empty page instead of wrapping around.
func skipOf(page, limit int64) int64 {
	offset := admin.Skip(page, limit)
	if offset < 0 {
		return 1<<63 - 1
	}
	return offset
}

func failed[T any](ctx context.Context, s *Service, message string, err error) sharedusecase.Result[T] {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleApartments)).Error(message, zap.Error(err))
	}
	return sharedusecase.Failed[T](message)
}
