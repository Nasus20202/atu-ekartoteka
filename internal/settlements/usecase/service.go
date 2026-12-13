// Package usecase holds the tenant settlement view flows.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// CodeForbidden is the result code for an account that may not read tenant
// data; the HTTP layer answers 403 with it.
const CodeForbidden sharedusecase.Code = "forbidden"

// Messages of the results (English; the SPA translates them).
const (
	forbiddenMessage = "Forbidden"
	notFoundMessage  = "Not found"
	failedMessage    = "Failed to load the data"
)

const moduleSettlements = "settlements"

// Users is the account store.
type Users interface {
	FindByID(ctx context.Context, id string) (*users.User, error)
}

// Settings is the settings store.
type Settings interface {
	TenantHistoryYearsBack(ctx context.Context) (int, error)
}

// Apartments is the apartment options store.
type Apartments interface {
	ListUserApartmentOptions(ctx context.Context, userID string) ([]apartments.ApartmentOption, error)
}

// Settlements is the settlement store.
type Settlements interface {
	ListUtilityPeriods(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.PeriodDTO, error)
	ListAnnualPeriods(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.PeriodDTO, error)
	FindUtilitySettlement(ctx context.Context, userID, apartmentID, id string, from time.Time) (*settlementsstore.UtilitySettlement, error)
	FindAnnualSettlement(ctx context.Context, userID, apartmentID, id string, from time.Time) (*settlementsstore.AnnualSettlement, error)
	ListMeterReadings(ctx context.Context, userID, apartmentID string, from time.Time, query settlements.ReadingsQuery) ([]settlementsstore.MeterReading, error)
	ListMeterOptions(ctx context.Context, userID, apartmentID string, from time.Time) ([]settlements.MeterOptionDTO, error)
}

// Service runs the tenant settlement flows.
type Service struct {
	Users                 Users
	Settings              Settings
	Apartments            Apartments
	Settlements           Settlements
	AdminSettlementsStore AdminSettlements
	// Importer is the store of the settlement PDF import.
	Importer ImportStore
	// Reader reads the pages of an uploaded settlement PDF.
	Reader PagesReader
	// Metrics counts and times the import runs; nil records nothing.
	Metrics *telemetry.ImportMetrics
	Logger  func(module string) *zap.Logger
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
		logging.FromContext(ctx, s.Logger(moduleSettlements)).Error(failedMessage, zap.Error(err))
	}
	return sharedusecase.Result[T]{Code: sharedusecase.CodeFailed, Message: failedMessage}
}

func forbidden[T any]() sharedusecase.Result[T] {
	return sharedusecase.Result[T]{Code: CodeForbidden, Message: forbiddenMessage}
}

// historyFrom is the first day of the history window, in UTC.
func (s *Service) historyFrom(ctx context.Context, now time.Time) (time.Time, error) {
	yearsBack, err := s.Settings.TenantHistoryYearsBack(ctx)
	if err != nil {
		return time.Time{}, err
	}
	startYear := period.HistoryStartYear(now, yearsBack)
	return time.Date(startYear, time.January, 1, 0, 0, 0, 0, time.UTC), nil
}
