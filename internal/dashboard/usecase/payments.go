package usecase

import (
	"context"
	"time"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// PaymentsOverview returns every apartment of an approved caller with its
// derived payments in the history window.
func (s *Service) PaymentsOverview(ctx context.Context, userID string, now time.Time) sharedusecase.Result[dashboard.PaymentsOverviewDto] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[dashboard.PaymentsOverviewDto](ctx, s, err)
	} else if !approved {
		return forbidden[dashboard.PaymentsOverviewDto]()
	}
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.PaymentsOverviewDto](ctx, s, err)
	}
	var list []apartmentsstore.TenantApartment
	var paymentList []payments.Payment
	err = sharedusecase.RunAll(ctx,
		func(ctx context.Context) error {
			rows, err := s.Apartments.ListUserApartments(ctx, userID)
			list = rows
			return err
		},
		func(ctx context.Context) error {
			rows, err := s.Payments.ListUserPayments(ctx, userID, contextDto.StartYear)
			paymentList = rows
			return err
		},
	)
	if err != nil {
		return failed[dashboard.PaymentsOverviewDto](ctx, s, err)
	}
	paymentList, err = s.derive(ctx, apartmentIDs(list), paymentList, contextDto.CutoffPeriod)
	if err != nil {
		return failed[dashboard.PaymentsOverviewDto](ctx, s, err)
	}
	byApartment := groupPayments(paymentList)
	apartmentDtos := make([]dashboard.PaymentsApartmentDto, len(list))
	for i, tenant := range list {
		apartmentDtos[i] = dashboard.ToPaymentsApartmentDto(tenant.Apartment, tenant.Hoa, byApartment[tenant.Apartment.ID])
	}
	return sharedusecase.Ok(dashboard.PaymentsOverviewDto{Apartments: apartmentDtos})
}

// PaymentDetails returns one payment year of an owned apartment. An invalid
// year, a year before the history window, an apartment that is not owned or
// a missing payment are all not found, as loadPaymentDetails did.
func (s *Service) PaymentDetails(ctx context.Context, userID, apartmentID, yearText string, now time.Time) sharedusecase.Result[dashboard.PaymentDetailsDto] {
	if approved, err := s.requireApproved(ctx, userID); err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	} else if !approved {
		return forbidden[dashboard.PaymentDetailsDto]()
	}
	year, ok := payments.ParsePaymentYear(yearText)
	if !ok {
		return sharedusecase.NotFound[dashboard.PaymentDetailsDto](notFoundMessage)
	}
	contextDto, err := s.contextOf(ctx, userID, now)
	if err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	}
	if year < contextDto.StartYear {
		return sharedusecase.NotFound[dashboard.PaymentDetailsDto](notFoundMessage)
	}
	tenant, err := s.Apartments.FindOwnedApartment(ctx, apartmentID, userID)
	if err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	}
	if tenant == nil {
		return sharedusecase.NotFound[dashboard.PaymentDetailsDto](notFoundMessage)
	}
	payment, err := s.Payments.FindApartmentPaymentByYear(ctx, apartmentID, userID, year)
	if err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	}
	if payment == nil {
		return sharedusecase.NotFound[dashboard.PaymentDetailsDto](notFoundMessage)
	}
	years, err := s.Payments.ListApartmentPaymentYears(ctx, apartmentID, userID, contextDto.StartYear)
	if err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	}
	sums, err := s.Charges.MonthlyChargeSums(ctx, []string{apartmentID}, period.YearStart(payment.Year), &contextDto.CutoffPeriod)
	if err != nil {
		return failed[dashboard.PaymentDetailsDto](ctx, s, err)
	}
	derived := payments.DerivePayment(*payment, sums[apartmentID], contextDto.CutoffPeriod)
	return sharedusecase.Ok(dashboard.PaymentDetailsDto{
		Apartment:    dashboard.ToPaymentApartmentDto(tenant.Apartment, tenant.Hoa),
		Payment:      payments.ToPdfDto(derived),
		PaymentYears: years,
		CutoffPeriod: contextDto.CutoffPeriod,
	})
}
