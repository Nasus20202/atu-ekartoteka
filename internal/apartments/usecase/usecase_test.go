package usecase

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

var testNow = time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local)

type fakeApartments struct {
	list      []apartments.Apartment
	total     int64
	detail    *apartmentsstore.AdminApartment
	notice    *hoa.HomeownersAssociation
	updated   *apartments.SetActiveDto
	hoaIDs    []string
	rows      []apartmentsstore.UnassignedApartmentRow
	keys      []apartmentsstore.AssignedAddressKey
	listErr   error
	noticeErr error
	detailErr error
	notifErr  error
	hoaIDsErr error
	rowsErr   error
	keysErr   error
}

func (f fakeApartments) ListAdminApartments(context.Context, apartmentsstore.AdminListFilter, int64, int64) ([]apartments.Apartment, int64, error) {
	return f.list, f.total, f.listErr
}
func (f fakeApartments) FindHoaNotice(context.Context, string) (*hoa.HomeownersAssociation, error) {
	return f.notice, f.noticeErr
}
func (f fakeApartments) FindAdminApartment(context.Context, string) (*apartmentsstore.AdminApartment, error) {
	return f.detail, f.detailErr
}
func (f fakeApartments) ListApartmentChargeNotifications(context.Context, string) ([]charges.Notification, error) {
	return nil, f.notifErr
}
func (f fakeApartments) SetApartmentActive(_ context.Context, _ string, _ bool) (*apartments.SetActiveDto, error) {
	return f.updated, nil
}
func (f fakeApartments) HoaIDsWithUnassigned(context.Context, []string, bool, int64, int64) ([]string, int64, error) {
	return f.hoaIDs, int64(len(f.hoaIDs)), f.hoaIDsErr
}
func (f fakeApartments) ListUnassignedApartments(context.Context, []string, []string, bool) ([]apartmentsstore.UnassignedApartmentRow, error) {
	return f.rows, f.rowsErr
}
func (f fakeApartments) AssignedAddressKeysOf(context.Context, []string) ([]apartmentsstore.AssignedAddressKey, error) {
	return f.keys, f.keysErr
}

type fakeCharges struct {
	sums       payments.MonthlyChargeSums
	chargesErr error
	sumsErr    error
}

func (f fakeCharges) ListAllApartmentCharges(context.Context, string) ([]charges.Charge, error) {
	return nil, f.chargesErr
}
func (f fakeCharges) MonthlyChargeSums(context.Context, []string, string, *string) (payments.MonthlyChargeSums, error) {
	return f.sums, f.sumsErr
}

type fakePayments struct {
	list        []payments.Payment
	paymentsErr error
}

func (f fakePayments) ListAllApartmentPayments(context.Context, string) ([]payments.Payment, error) {
	return f.list, f.paymentsErr
}

type fakeUsers struct {
	emails []string
	err    error
}

func (f fakeUsers) ListAllUserEmails(context.Context) ([]string, error) { return f.emails, f.err }

type fakeSettlements struct {
	result sharedusecase.Result[settlements.ApartmentSettlementsDTO]
}

func (f fakeSettlements) AdminApartmentSettlements(context.Context, string, settlements.Selection) sharedusecase.Result[settlements.ApartmentSettlementsDTO] {
	return f.result
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func newTestService(apts fakeApartments, sett fakeSettlements) *Service {
	return &Service{
		Apartments: apts, Charges: fakeCharges{}, Payments: fakePayments{},
		Users: fakeUsers{}, Settlements: sett,
	}
}

func TestList(t *testing.T) {
	t.Parallel()
	header := "Head"
	apts := fakeApartments{
		list:   []apartments.Apartment{{ID: "a1", Number: "1"}},
		total:  21,
		notice: &hoa.HomeownersAssociation{ID: "h1", ExternalID: "e1", Name: "One", Header: &header},
	}
	s := newTestService(apts, fakeSettlements{})
	query := admin.ParseApartmentsQuery(mustQuery("hoaId=h1&page=2&limit=20"))
	result := s.List(context.Background(), query)
	require.True(t, result.OK, "list = %+v", result)
	require.Equal(t, 1, len(result.Data.Apartments), "list = %+v", result)
	require.Equal(t, "a1", result.Data.Apartments[0].ID, "list = %+v", result)
	assert.NotNil(t, result.Data.Hoa, "hoa = %+v", result.Data.Hoa)
	assert.NotNil(t, result.Data.Hoa.Header, "hoa = %+v", result.Data.Hoa)
	assert.Equal(t, "Head", *result.Data.Hoa.Header, "hoa = %+v", result.Data.Hoa)
	assert.Equal(t, int64(2), result.Data.Pagination.Page, "pagination = %+v", result.Data.Pagination)
	assert.Equal(t, int64(21), result.Data.Pagination.Total, "pagination = %+v", result.Data.Pagination)
	assert.Equal(t, int64(2), result.Data.Pagination.TotalPages, "pagination = %+v", result.Data.Pagination)
	// Without a hoaId there is no notice block.
	result = s.List(context.Background(), admin.ParseApartmentsQuery(mustQuery("")))
	assert.True(t, result.OK, "no hoa = %+v", result.Data)
	assert.Nil(t, result.Data.Hoa, "no hoa = %+v", result.Data)
}

func mustQuery(raw string) url.Values {
	values, err := url.ParseQuery(raw)
	if err != nil {
		panic(err)
	}
	return values
}

func TestDetail(t *testing.T) {
	t.Parallel()
	user := &apartments.AssignedUserDto{ID: "u1", Email: "a@example.com"}
	detail := &apartmentsstore.AdminApartment{
		Apartment: apartments.Apartment{ID: "a1", Number: "1"},
		Hoa:       hoa.HomeownersAssociation{ID: "h1", ExternalID: "e1", Name: "One"},
		User:      user,
	}
	payment := payments.Payment{ID: "p1", ApartmentID: "a1", Year: 2025, OpeningBalance: dec("100")}
	payment.Payments[0] = dec("50")
	s := &Service{
		Apartments: fakeApartments{detail: detail},
		Charges:    fakeCharges{sums: payments.MonthlyChargeSums{"a1": {"202501": dec("30")}}},
		Payments:   fakePayments{list: []payments.Payment{payment}},
		Users:      fakeUsers{},
		Settlements: fakeSettlements{result: sharedusecase.Ok(settlements.ApartmentSettlementsDTO{
			UtilityPeriods: []settlements.PeriodDTO{}, Readings: []settlements.MeterReadingDTO{},
			ReadingMeters: []settlements.MeterOptionDTO{}, AnnualPeriods: []settlements.PeriodDTO{},
		})},
	}
	result := s.Detail(context.Background(), "a1", settlements.Selection{}, testNow)
	require.True(t, result.OK, "detail = %+v", result)
	assert.NotNil(t, result.Data.User, "user = %+v", result.Data.User)
	assert.Equal(t, "a@example.com", result.Data.User.Email, "user = %+v", result.Data.User)
	assert.Equal(t, 1, len(result.Data.Payments), "payments = %+v, want derived closing 120", result.Data.Payments)
	assert.True(t, result.Data.Payments[0].CalculatedClosingBalance.Equal(dec("120")), "payments = %+v, want derived closing 120", result.Data.Payments)
	assert.NotNil(t, result.Data.Settlements, "settlements = nil")

	missing := newTestService(fakeApartments{}, fakeSettlements{})
	result = missing.Detail(context.Background(), "gone", settlements.Selection{}, testNow)
	assert.False(t, result.OK, "missing = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing = %+v, want not-found", result)

	noSettlements := &Service{
		Apartments: s.Apartments, Charges: s.Charges, Payments: s.Payments, Users: s.Users,
		Settlements: fakeSettlements{result: sharedusecase.NotFound[settlements.ApartmentSettlementsDTO]("Not found")},
	}
	result = noSettlements.Detail(context.Background(), "a1", settlements.Selection{}, testNow)
	assert.False(t, result.OK, "foreign settlement selection = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "foreign settlement selection = %+v, want not-found", result)
}

func TestSetActive(t *testing.T) {
	t.Parallel()
	active := true
	s := newTestService(fakeApartments{updated: &apartments.SetActiveDto{ID: "a1", IsActive: true}}, fakeSettlements{})
	result := s.SetActive(context.Background(), "a1", &active)
	assert.True(t, result.OK, "set active = %+v", result)
	assert.True(t, result.Data.IsActive, "set active = %+v", result)
	for _, tc := range []struct {
		id string
		v  *bool
	}{{"", &active}, {"a1", nil}} {
		result := s.SetActive(context.Background(), tc.id, tc.v)
		assert.False(t, result.OK, "invalid = %+v", result)
		assert.Equal(t, sharedusecase.CodeInvalid, result.Code, "invalid = %+v", result)
		assert.Equal(t, invalidMessage, result.Message, "invalid = %+v", result)
	}
	missing := newTestService(fakeApartments{}, fakeSettlements{})
	result = missing.SetActive(context.Background(), "gone", &active)
	assert.False(t, result.OK, "missing = %+v, want failed", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "missing = %+v, want failed", result)
	assert.Equal(t, statusFailedMessage, result.Message, "missing = %+v, want failed", result)
}

func TestUnassigned(t *testing.T) {
	t.Parallel()
	building := "A"
	apts := fakeApartments{
		hoaIDs: []string{"h1"},
		rows: []apartmentsstore.UnassignedApartmentRow{
			{ID: "a1", Number: "1", Building: &building, HoaID: "h1", HoaName: "One"},
		},
		keys: []apartmentsstore.AssignedAddressKey{{HoaID: "h1", Building: &building, Number: "1"}},
	}
	s := &Service{Apartments: apts, Users: fakeUsers{emails: []string{"a@example.com"}}}
	result := s.Unassigned(context.Background(), true, 1, 10)
	require.True(t, result.OK, "unassigned = %+v", result)
	require.Equal(t, 1, len(result.Data.Hoas), "unassigned = %+v", result)
	require.Equal(t, 1, len(result.Data.Hoas[0].Apartments), "unassigned = %+v", result)
	require.True(t, result.Data.Hoas[0].Apartments[0].HasTwinWithTenant, "unassigned = %+v", result)
	assert.Equal(t, int64(1), result.Data.Pagination.Total, "pagination = %+v", result.Data.Pagination)
	assert.Equal(t, int64(1), result.Data.Pagination.TotalPages, "pagination = %+v", result.Data.Pagination)
}
