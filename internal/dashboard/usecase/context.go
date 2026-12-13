package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Context returns the dashboard context of the caller for the request clock.
func (s *Service) Context(ctx context.Context, userID string, now time.Time) sharedusecase.Result[dashboard.ContextDto] {
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.ContextDto](ctx, s, err)
	}
	return sharedusecase.Ok(contextDto)
}

// ChargeTotals returns the charge totals of the current and previous period.
func (s *Service) ChargeTotals(ctx context.Context, userID string, now time.Time) sharedusecase.Result[dashboard.ChargeTotalsDto] {
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.ChargeTotalsDto](ctx, s, err)
	}
	periods := []string{contextDto.CurrentPeriod, contextDto.PreviousPeriod}
	totals, err := s.Charges.TotalsByPeriod(ctx, userID, period.YearStart(contextDto.StartYear), periods)
	if err != nil {
		return failed[dashboard.ChargeTotalsDto](ctx, s, err)
	}
	return sharedusecase.Ok(dashboard.ChargeTotalsDto{
		Current:  dashboard.PeriodTotalDto{Period: contextDto.CurrentPeriod, Count: totals.Of(contextDto.CurrentPeriod).Count, Total: totals.Of(contextDto.CurrentPeriod).Total},
		Previous: dashboard.PeriodTotalDto{Period: contextDto.PreviousPeriod, Count: totals.Of(contextDto.PreviousPeriod).Count, Total: totals.Of(contextDto.PreviousPeriod).Total},
	})
}

// MonthlyCharges returns the monthly charge sums of every apartment of the
// caller from the start year, oldest period first.
func (s *Service) MonthlyCharges(ctx context.Context, userID string, now time.Time) sharedusecase.Result[[]dashboard.MonthlyChargesDto] {
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[[]dashboard.MonthlyChargesDto](ctx, s, err)
	}
	list, err := s.Apartments.ListUserApartments(ctx, userID)
	if err != nil {
		return failed[[]dashboard.MonthlyChargesDto](ctx, s, err)
	}
	sums, err := s.Charges.MonthlyChargeSums(ctx, apartmentIDs(list), period.YearStart(contextDto.StartYear), nil)
	if err != nil {
		return failed[[]dashboard.MonthlyChargesDto](ctx, s, err)
	}
	result := make([]dashboard.MonthlyChargesDto, len(list))
	for i, tenant := range list {
		byPeriod := sums[tenant.Apartment.ID]
		periods := make([]string, 0, len(byPeriod))
		for chargePeriod := range byPeriod {
			periods = append(periods, chargePeriod)
		}
		slices.Sort(periods)
		chargesList := make([]dashboard.MonthlyChargeDto, len(periods))
		for j, chargePeriod := range periods {
			chargesList[j] = dashboard.MonthlyChargeDto{Period: chargePeriod, TotalAmount: byPeriod[chargePeriod]}
		}
		result[i] = dashboard.MonthlyChargesDto{ApartmentID: tenant.Apartment.ID, Charges: chargesList}
	}
	return sharedusecase.Ok(result)
}
