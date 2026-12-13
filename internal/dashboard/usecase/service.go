// Package usecase holds the tenant dashboard, charges and payments flows.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// CodeForbidden is the result code for an account that may not read tenant
// data; the HTTP layer answers 403 with it.
const CodeForbidden sharedusecase.Code = "forbidden"

// Messages of the results (English; the SPA translates them).
const (
	forbiddenMessage    = "Forbidden"
	userNotFoundMessage = "User not found"
	notFoundMessage     = "Not found"
	failedMessage       = "Failed to load the data"
)

const moduleDashboard = "dashboard"

// Users is the account store.
type Users interface {
	FindByID(ctx context.Context, id string) (*users.User, error)
}

// Settings is the settings store.
type Settings interface {
	TenantHistoryYearsBack(ctx context.Context) (int, error)
}

// Apartments is the apartment store.
type Apartments interface {
	ListUserApartments(ctx context.Context, userID string) ([]apartmentsstore.TenantApartment, error)
	FindOwnedApartment(ctx context.Context, apartmentID, userID string) (*apartmentsstore.TenantApartment, error)
	ListUserChargeNotifications(ctx context.Context, userID string) ([]charges.Notification, error)
}

// Charges is the charge store.
type Charges interface {
	TotalsByPeriod(ctx context.Context, userID, fromPeriod string, periods []string) (charges.TotalsByPeriod, error)
	MonthlyChargeSums(ctx context.Context, apartmentIDs []string, fromPeriod string, toPeriod *string) (payments.MonthlyChargeSums, error)
	ListUserCharges(ctx context.Context, userID, fromPeriod, toPeriod string) ([]charges.Charge, error)
	ListApartmentCharges(ctx context.Context, apartmentID, fromPeriod, toPeriod string) ([]charges.Charge, error)
}

// Payments is the payment store.
type Payments interface {
	ListUserPayments(ctx context.Context, userID string, startYear int) ([]payments.Payment, error)
	FindApartmentPaymentByYear(ctx context.Context, apartmentID, userID string, year int) (*payments.Payment, error)
	ListApartmentPaymentYears(ctx context.Context, apartmentID, userID string, startYear int) ([]int, error)
}

// Service runs the tenant flows.
type Service struct {
	Users      Users
	Settings   Settings
	Apartments Apartments
	Charges    Charges
	Payments   Payments
	Logger     func(module string) *zap.Logger
}

// contextOf reads the history window of the settings for the request clock.
func (s *Service) contextOf(ctx context.Context, userID string, now time.Time) (dashboard.ContextDto, error) {
	yearsBack, err := s.Settings.TenantHistoryYearsBack(ctx)
	if err != nil {
		return dashboard.ContextDto{}, err
	}
	periods := charges.GetDashboardPeriods(now)
	return dashboard.ContextDto{
		UserID:         userID,
		StartYear:      period.HistoryStartYear(now, yearsBack),
		CurrentPeriod:  periods.CurrentPeriod,
		PreviousPeriod: periods.PreviousPeriod,
		CutoffPeriod:   periods.CurrentPeriod,
	}, nil
}

// requireApproved reports whether the account exists and is approved.
func (s *Service) requireApproved(ctx context.Context, userID string) (bool, error) {
	user, err := s.Users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return false, err
	}
	access := &auth.Access{Role: user.Role, Status: user.Status}
	return auth.IsApprovedAccount(access), nil
}

func failed[T any](ctx context.Context, s *Service, err error) sharedusecase.Result[T] {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleDashboard)).Error(failedMessage, zap.Error(err))
	}
	return sharedusecase.Result[T]{Code: sharedusecase.CodeFailed, Message: failedMessage}
}

func forbidden[T any]() sharedusecase.Result[T] {
	return sharedusecase.Result[T]{Code: CodeForbidden, Message: forbiddenMessage}
}

// derive fills the calculated figures of the payments from one grouped
// monthly-sums query, from the earliest payment year to maxPeriod.
func (s *Service) derive(ctx context.Context, apartmentIDs []string, list []payments.Payment, maxPeriod string) ([]payments.Payment, error) {
	if len(list) == 0 {
		return list, nil
	}
	minYear := list[0].Year
	for _, payment := range list {
		if payment.Year < minYear {
			minYear = payment.Year
		}
	}
	sums, err := s.Charges.MonthlyChargeSums(ctx, apartmentIDs, period.YearStart(minYear), &maxPeriod)
	if err != nil {
		return nil, err
	}
	return payments.DerivePayments(list, sums, maxPeriod), nil
}

func apartmentIDs(list []apartmentsstore.TenantApartment) []string {
	ids := make([]string, len(list))
	for i, tenant := range list {
		ids[i] = tenant.Apartment.ID
	}
	return ids
}

func groupPayments(list []payments.Payment) map[string][]payments.Payment {
	byApartment := map[string][]payments.Payment{}
	for _, payment := range list {
		byApartment[payment.ApartmentID] = append(byApartment[payment.ApartmentID], payment)
	}
	return byApartment
}

func groupNotifications(list []charges.Notification) map[string][]charges.Notification {
	byApartment := map[string][]charges.Notification{}
	for _, notification := range list {
		byApartment[notification.ApartmentID] = append(byApartment[notification.ApartmentID], notification)
	}
	return byApartment
}

func groupCharges(list []charges.Charge) map[string][]charges.Charge {
	byApartment := map[string][]charges.Charge{}
	for _, charge := range list {
		byApartment[charge.ApartmentID] = append(byApartment[charge.ApartmentID], charge)
	}
	return byApartment
}
