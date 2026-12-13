package usecase

import (
	"context"
	"time"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// ChargesOverview returns every apartment of an approved caller with its
// charges in the history window.
func (s *Service) ChargesOverview(ctx context.Context, userID string, now time.Time) sharedusecase.Result[dashboard.ChargesOverviewDto] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[dashboard.ChargesOverviewDto](ctx, s, err)
	} else if !approved {
		return forbidden[dashboard.ChargesOverviewDto]()
	}
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.ChargesOverviewDto](ctx, s, err)
	}
	var list []apartmentsstore.TenantApartment
	var chargeList []charges.Charge
	err = sharedusecase.RunAll(ctx,
		func(ctx context.Context) error {
			rows, err := s.Apartments.ListUserApartments(ctx, userID)
			list = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := s.Charges.ListUserCharges(ctx, userID, period.YearStart(contextDto.StartYear), contextDto.CutoffPeriod)
			chargeList = rows
			return err
		},
	)
	if err != nil {
		return failed[dashboard.ChargesOverviewDto](ctx, s, err)
	}
	byApartment := groupCharges(chargeList)
	apartmentDtos := make([]dashboard.ChargesApartmentDto, len(list))
	for i, tenant := range list {
		apartmentDtos[i] = dashboard.ToChargesApartmentDto(tenant.Apartment, tenant.Hoa, byApartment[tenant.Apartment.ID])
	}
	return sharedusecase.Ok(dashboard.ChargesOverviewDto{Apartments: apartmentDtos})
}

// ApartmentCharges returns one owned apartment with its charges in the
// window, newest period first.
func (s *Service) ApartmentCharges(ctx context.Context, userID, apartmentID string, now time.Time) sharedusecase.Result[dashboard.ApartmentChargesDto] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[dashboard.ApartmentChargesDto](ctx, s, err)
	} else if !approved {
		return forbidden[dashboard.ApartmentChargesDto]()
	}
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.ApartmentChargesDto](ctx, s, err)
	}
	tenant, err := s.Apartments.FindOwnedApartment(ctx, apartmentID, userID)
	if err != nil {
		return failed[dashboard.ApartmentChargesDto](ctx, s, err)
	}
	if tenant == nil {
		return sharedusecase.NotFound[dashboard.ApartmentChargesDto](notFoundMessage)
	}
	chargeList, err := s.Charges.ListApartmentCharges(ctx, apartmentID, period.YearStart(contextDto.StartYear), contextDto.CutoffPeriod)
	if err != nil {
		return failed[dashboard.ApartmentChargesDto](ctx, s, err)
	}
	return sharedusecase.Ok(dashboard.ToApartmentChargesDto(tenant.Apartment, tenant.Hoa, chargeList))
}
