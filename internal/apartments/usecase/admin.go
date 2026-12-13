package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// DetailResponse is the admin apartment detail: the apartment with its
// charges, notifications and derived payments, and its settlements.
type DetailResponse struct {
	_ struct{} `description:"Full admin view of one apartment: association, assignee, charges, payments and settlement views."`
	apartments.DetailDto
	Settlements *settlements.ApartmentSettlementsDTO `json:"settlements" description:"Settlement documents stored for the apartment (utility and annual); empty when none were imported." required:"true"`
}

// List returns one page of the admin apartment list.
func (s *Service) List(ctx context.Context, query admin.ApartmentsQuery) sharedusecase.Result[apartments.PageDto] {
	filter := apartmentsstore.AdminListFilter{
		HoaID: query.HoaID, Search: apartments.BuildSearch(query.Search),
		ActiveOnly: query.ActiveOnly, AssignableTo: query.AssignableTo,
		Sort: string(query.Sort), Order: string(query.Order),
	}
	rows, total, err := s.Apartments.ListAdminApartments(ctx, filter, query.Limit, skipOf(query.Page, query.Limit))
	if err != nil {
		return failed[apartments.PageDto](ctx, s, listFailedMessage, err)
	}
	dtos := make([]apartments.SummaryDto, len(rows))
	for i, row := range rows {
		dtos[i] = apartments.ToSummaryDto(row)
	}
	page := apartments.PageDto{
		Apartments: dtos,
		Pagination: toPagination(query.Page, query.Limit, total),
	}
	if query.HoaID != "" {
		notice, err := s.Apartments.FindHoaNotice(ctx, query.HoaID)
		if err != nil {
			return failed[apartments.PageDto](ctx, s, listFailedMessage, err)
		}
		if notice != nil {
			dto := apartments.ToHoaNoticeDto(*notice)
			page.Hoa = &dto
		}
	}
	return sharedusecase.Ok(page)
}

// Detail returns one apartment of any association with everything the admin
// detail shows. The association id is part of the address but, as in the old
// page, the record is read by the apartment id alone. Every charge and
// payment is listed newest first; the payments carry figures derived from
// the charges up to the current period.
func (s *Service) Detail(ctx context.Context, apartmentID string, selection settlements.Selection, now time.Time) sharedusecase.Result[DetailResponse] {
	found, err := s.Apartments.FindAdminApartment(ctx, apartmentID)
	if err != nil {
		return failed[DetailResponse](ctx, s, detailFailedMessage, err)
	}
	if found == nil {
		return sharedusecase.NotFound[DetailResponse](notFoundMessage)
	}
	chargeList, err := s.Charges.ListAllApartmentCharges(ctx, apartmentID)
	if err != nil {
		return failed[DetailResponse](ctx, s, detailFailedMessage, err)
	}
	notifications, err := s.Apartments.ListApartmentChargeNotifications(ctx, apartmentID)
	if err != nil {
		return failed[DetailResponse](ctx, s, detailFailedMessage, err)
	}
	paymentList, err := s.Payments.ListAllApartmentPayments(ctx, apartmentID)
	if err != nil {
		return failed[DetailResponse](ctx, s, detailFailedMessage, err)
	}
	paymentList, err = s.derive(ctx, apartmentID, paymentList, period.FromDate(now))
	if err != nil {
		return failed[DetailResponse](ctx, s, detailFailedMessage, err)
	}
	settlementsResult := s.Settlements.AdminApartmentSettlements(ctx, apartmentID, selection)
	if !settlementsResult.OK {
		return sharedusecase.Failure[DetailResponse](settlementsResult)
	}
	data := settlementsResult.Data
	return sharedusecase.Ok(DetailResponse{
		DetailDto: apartments.ToDetailDto(apartments.DetailSource{
			Apartment: found.Apartment, HomeownersAssociation: found.Hoa, User: found.User,
			Charges: chargeList, ChargeNotifications: notifications, Payments: paymentList,
		}),
		Settlements: &data,
	})
}

func (s *Service) derive(ctx context.Context, apartmentID string, list []payments.Payment, maxPeriod string) ([]payments.Payment, error) {
	if len(list) == 0 {
		return list, nil
	}
	minYear := list[0].Year
	for _, payment := range list {
		if payment.Year < minYear {
			minYear = payment.Year
		}
	}
	sums, err := s.Charges.MonthlyChargeSums(ctx, []string{apartmentID}, period.YearStart(minYear), &maxPeriod)
	if err != nil {
		return nil, err
	}
	return payments.DerivePayments(list, sums, maxPeriod), nil
}

func toPagination(page, limit, total int64) apartments.Pagination {
	pagination := admin.ToPagination(page, limit, total)
	return apartments.Pagination{
		Page: pagination.Page, Limit: pagination.Limit,
		Total: pagination.Total, TotalPages: pagination.TotalPages,
	}
}

// SetActive changes the activity of an apartment.
func (s *Service) SetActive(ctx context.Context, apartmentID string, isActive *bool) sharedusecase.Result[apartments.SetActiveDto] {
	if apartmentID == "" || isActive == nil {
		return sharedusecase.Invalid[apartments.SetActiveDto](invalidMessage)
	}
	updated, err := s.Apartments.SetApartmentActive(ctx, apartmentID, *isActive)
	if err != nil {
		return failed[apartments.SetActiveDto](ctx, s, statusFailedMessage, err)
	}
	if updated == nil {
		return failed[apartments.SetActiveDto](ctx, s, statusFailedMessage, errApartmentMissing)
	}
	return sharedusecase.Ok(*updated)
}
