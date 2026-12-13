package usecase

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var now = time.Date(2026, 3, 15, 10, 0, 0, 0, time.Local)

type fakeUsers struct {
	user *users.User
	err  error
}

func (f fakeUsers) FindByID(context.Context, string) (*users.User, error) { return f.user, f.err }

type fakeSettings struct {
	yearsBack int
	err       error
}

func (f fakeSettings) TenantHistoryYearsBack(context.Context) (int, error) { return f.yearsBack, f.err }

type fakeApartments struct {
	list          []apartmentsstore.TenantApartment
	owned         *apartmentsstore.TenantApartment
	notifications []charges.Notification
	err           error
}

func (f fakeApartments) ListUserApartments(context.Context, string) ([]apartmentsstore.TenantApartment, error) {
	return f.list, f.err
}
func (f fakeApartments) FindOwnedApartment(context.Context, string, string) (*apartmentsstore.TenantApartment, error) {
	return f.owned, f.err
}
func (f fakeApartments) ListUserChargeNotifications(context.Context, string) ([]charges.Notification, error) {
	return f.notifications, f.err
}

type fakeCharges struct {
	err         error
	totals      charges.TotalsByPeriod
	sums        payments.MonthlyChargeSums
	userCharges []charges.Charge
	aptCharges  []charges.Charge
	sumsFrom    string
	sumsTo      *string
}

func (f *fakeCharges) TotalsByPeriod(context.Context, string, string, []string) (charges.TotalsByPeriod, error) {
	return f.totals, f.err
}
func (f *fakeCharges) MonthlyChargeSums(_ context.Context, _ []string, from string, to *string) (payments.MonthlyChargeSums, error) {
	f.sumsFrom, f.sumsTo = from, to
	return f.sums, f.err
}
func (f *fakeCharges) ListUserCharges(context.Context, string, string, string) ([]charges.Charge, error) {
	return f.userCharges, f.err
}
func (f *fakeCharges) ListApartmentCharges(context.Context, string, string, string) ([]charges.Charge, error) {
	return f.aptCharges, f.err
}

type fakePayments struct {
	err    error
	list   []payments.Payment
	byYear *payments.Payment
	years  []int
}

func (f fakePayments) ListUserPayments(context.Context, string, int) ([]payments.Payment, error) {
	return f.list, f.err
}
func (f fakePayments) FindApartmentPaymentByYear(context.Context, string, string, int) (*payments.Payment, error) {
	return f.byYear, f.err
}
func (f fakePayments) ListApartmentPaymentYears(context.Context, string, string, int) ([]int, error) {
	return f.years, f.err
}

func tenant(id, number string) apartmentsstore.TenantApartment {
	return apartmentsstore.TenantApartment{
		Apartment: apartments.Apartment{ID: id, Number: number},
		Hoa:       hoa.HomeownersAssociation{ID: "h1", ExternalID: "ext-h1", Name: "HOA One"},
	}
}

func newService(user *users.User, apts fakeApartments, ch *fakeCharges, pays fakePayments) *Service {
	return &Service{
		Users: fakeUsers{user: user}, Settings: fakeSettings{yearsBack: 2},
		Apartments: apts, Charges: ch, Payments: pays,
	}
}

func approvedUser() *users.User {
	return &users.User{ID: "u1", Email: "a@example.com", Role: users.RoleTenant, Status: users.StatusApproved}
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func payment2025() payments.Payment {
	payment := payments.Payment{
		ID: "p1", ApartmentID: "a1", Year: 2025, OpeningBalance: dec("100"),
	}
	payment.Payments[0] = dec("50")
	return payment
}

func sums2025() payments.MonthlyChargeSums {
	return payments.MonthlyChargeSums{
		"a1": {"202501": dec("30"), "202502": dec("10")},
	}
}

func TestContext(t *testing.T) {
	t.Parallel()
	s := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	result := s.Context(context.Background(), "u1", now)
	require.True(t, result.OK, "result = %+v", result)
	want := "u1/2024/202603/202602/202603"
	got := result.Data
	assert.Equal(t, "u1", got.UserID, "context = %+v, want %s", got, want)
	assert.Equal(t, 2024, got.StartYear, "context = %+v, want %s", got, want)
	assert.Equal(t, "202603", got.CurrentPeriod, "context = %+v, want %s", got, want)
	assert.Equal(t, "202602", got.PreviousPeriod, "context = %+v, want %s", got, want)
	assert.Equal(t, "202603", got.CutoffPeriod, "context = %+v, want %s", got, want)
}

func TestChargeTotals(t *testing.T) {
	t.Parallel()
	ch := &fakeCharges{totals: charges.TotalsByPeriod{
		"202603": {Count: 3, Total: dec("123.4000")},
	}}
	s := newService(approvedUser(), fakeApartments{}, ch, fakePayments{})
	result := s.ChargeTotals(context.Background(), "u1", now)
	assert.True(t, result.OK, "current = %+v", result)
	assert.Equal(t, "202603", result.Data.Current.Period, "current = %+v", result)
	assert.Equal(t, 3, result.Data.Current.Count, "current = %+v", result)
	assert.True(t, result.Data.Current.Total.Equal(dec("123.4")), "current = %+v", result)
	assert.Equal(t, "202602", result.Data.Previous.Period, "previous = %+v, want zero total", result.Data.Previous)
	assert.Equal(t, 0, result.Data.Previous.Count, "previous = %+v, want zero total", result.Data.Previous)
	assert.True(t, result.Data.Previous.Total.IsZero(), "previous = %+v, want zero total", result.Data.Previous)
}

func TestMonthlyCharges(t *testing.T) {
	t.Parallel()
	ch := &fakeCharges{sums: payments.MonthlyChargeSums{
		"a1": {"202502": dec("10"), "202501": dec("30")},
	}}
	apts := fakeApartments{list: []apartmentsstore.TenantApartment{tenant("a1", "1"), tenant("a2", "2")}}
	s := newService(approvedUser(), apts, ch, fakePayments{})
	result := s.MonthlyCharges(context.Background(), "u1", now)
	require.True(t, result.OK, "result = %+v", result)
	require.Equal(t, 2, len(result.Data), "result = %+v", result)
	assert.Equal(t, 2, len(result.Data[0].Charges), "a1 charges = %+v, want sorted periods", result.Data[0].Charges)
	assert.Equal(t, "202501", result.Data[0].Charges[0].Period, "a1 charges = %+v, want sorted periods", result.Data[0].Charges)
	assert.True(t, result.Data[0].Charges[0].TotalAmount.Equal(dec("30")), "a1 charges = %+v, want sorted periods", result.Data[0].Charges)
	assert.Equal(t, "202502", result.Data[0].Charges[1].Period, "a1 charges = %+v, want sorted periods", result.Data[0].Charges)
	assert.NotNil(t, result.Data[1].Charges, "a2 charges = %+v, want empty non-nil", result.Data[1].Charges)
	assert.Equal(t, 0, len(result.Data[1].Charges), "a2 charges = %+v, want empty non-nil", result.Data[1].Charges)
	assert.Equal(t, "202401", ch.sumsFrom, "sums window = %q %v, want 202401 nil", ch.sumsFrom, ch.sumsTo)
	assert.Nil(t, ch.sumsTo, "sums window = %q %v, want 202401 nil", ch.sumsFrom, ch.sumsTo)
}

func TestDashboardUserMissing(t *testing.T) {
	t.Parallel()
	s := newService(nil, fakeApartments{}, &fakeCharges{}, fakePayments{})
	result := s.DashboardUser(context.Background(), "gone", now)
	assert.False(t, result.OK, "result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "result = %+v, want not-found", result)
}

func TestDashboardUserDerivesPayments(t *testing.T) {
	t.Parallel()
	ch := &fakeCharges{sums: sums2025()}
	apts := fakeApartments{
		list: []apartmentsstore.TenantApartment{tenant("a1", "1")},
		notifications: []charges.Notification{
			{ID: "n1", LineNo: 1, ApartmentID: "a1", Description: "x", TotalAmount: dec("5")},
		},
	}
	s := newService(approvedUser(), apts, ch, fakePayments{list: []payments.Payment{payment2025()}})
	result := s.DashboardUser(context.Background(), "u1", now)
	require.True(t, result.OK, "result = %+v", result)
	require.Equal(t, 1, len(result.Data.Apartments), "data = %+v", result.Data)
	require.Equal(t, 1, len(result.Data.Apartments[0].Payments), "data = %+v", result.Data)
	payment := result.Data.Apartments[0].Payments[0]
	assert.True(t, payment.CalculatedClosingBalance.Equal(dec("110")), "closing = %s, want 110", payment.CalculatedClosingBalance)
	assert.True(t, payment.CalculatedCharges[0].Equal(dec("30")), "calculated charges = %v", payment.CalculatedCharges)
	assert.True(t, payment.CalculatedCharges[1].Equal(dec("10")), "calculated charges = %v", payment.CalculatedCharges)
	assert.Equal(t, 1, len(result.Data.Apartments[0].ChargeNotifications), "notifications = %+v", result.Data.Apartments[0].ChargeNotifications)
	assert.Equal(t, "202501", ch.sumsFrom, "sums window = %q %v, want 202501..202603", ch.sumsFrom, ch.sumsTo)
	assert.NotNil(t, ch.sumsTo, "sums window = %q %v, want 202501..202603", ch.sumsFrom, ch.sumsTo)
	assert.Equal(t, "202603", *ch.sumsTo, "sums window = %q %v, want 202501..202603", ch.sumsFrom, ch.sumsTo)
}

func TestChargesOverviewForbidden(t *testing.T) {
	t.Parallel()
	pending := &users.User{ID: "u1", Role: users.RoleTenant, Status: users.StatusPending}
	for name, user := range map[string]*users.User{"pending": pending, "missing": nil} {
		s := newService(user, fakeApartments{}, &fakeCharges{}, fakePayments{})
		result := s.ChargesOverview(context.Background(), "u1", now)
		assert.False(t, result.OK, "%s: result = %+v, want forbidden", name, result)
		assert.Equal(t, CodeForbidden, result.Code, "%s: result = %+v, want forbidden", name, result)
	}
}

func TestApartmentCharges(t *testing.T) {
	t.Parallel()
	owned := tenant("a1", "1")
	apts := fakeApartments{owned: &owned}
	ch := &fakeCharges{aptCharges: []charges.Charge{
		{ID: "c1", ApartmentID: "a1", Period: "202603", ExternalLineNo: 1, TotalAmount: dec("7")},
	}}
	s := newService(approvedUser(), apts, ch, fakePayments{})
	result := s.ApartmentCharges(context.Background(), "u1", "a1", now)
	assert.True(t, result.OK, "result = %+v", result)
	assert.Equal(t, "a1", result.Data.ID, "result = %+v", result)
	assert.Equal(t, 1, len(result.Data.Charges), "result = %+v", result)
	assert.Equal(t, "202603", result.Data.Charges[0].Period, "result = %+v", result)
	assert.Equal(t, "HOA One", result.Data.HomeownersAssociation.Name, "result = %+v", result)

	s = newService(approvedUser(), fakeApartments{}, ch, fakePayments{})
	result = s.ApartmentCharges(context.Background(), "u1", "foreign", now)
	assert.False(t, result.OK, "not owned: result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "not owned: result = %+v, want not-found", result)
}

func TestPaymentsOverviewForbidden(t *testing.T) {
	t.Parallel()
	s := newService(nil, fakeApartments{}, &fakeCharges{}, fakePayments{})
	result := s.PaymentsOverview(context.Background(), "u1", now)
	assert.False(t, result.OK, "result = %+v, want forbidden", result)
	assert.Equal(t, CodeForbidden, result.Code, "result = %+v, want forbidden", result)
}

func TestPaymentDetails(t *testing.T) {
	t.Parallel()
	owned := tenant("a1", "1")
	apts := fakeApartments{owned: &owned}
	ch := &fakeCharges{sums: sums2025()}
	payment := payment2025()
	s := newService(approvedUser(), apts, ch, fakePayments{byYear: &payment, years: []int{2025, 2024}})

	result := s.PaymentDetails(context.Background(), "u1", "a1", "2025", now)
	require.True(t, result.OK, "result = %+v", result)
	assert.Equal(t, 2025, result.Data.Payment.Year, "data = %+v", result.Data)
	assert.True(t, result.Data.Payment.CalculatedClosingBalance.Equal(dec("110")), "data = %+v", result.Data)
	assert.Equal(t, "202603", result.Data.CutoffPeriod, "data = %+v", result.Data)
	assert.Equal(t, 2, len(result.Data.PaymentYears), "data = %+v", result.Data)
	assert.Equal(t, "a1", result.Data.Apartment.ID, "data = %+v", result.Data)

	for name, year := range map[string]string{"invalid": "abc", "out of range": "1899", "before window": "2020"} {
		result := s.PaymentDetails(context.Background(), "u1", "a1", year, now)
		assert.False(t, result.OK, "%s (%s): result = %+v, want not-found", name, year, result)
		assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "%s (%s): result = %+v, want not-found", name, year, result)
	}

	s = newService(approvedUser(), fakeApartments{}, ch, fakePayments{byYear: &payment})
	result = s.PaymentDetails(context.Background(), "u1", "foreign", "2025", now)
	assert.False(t, result.OK, "not owned: result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "not owned: result = %+v, want not-found", result)

	s = newService(approvedUser(), apts, ch, fakePayments{})
	result = s.PaymentDetails(context.Background(), "u1", "a1", "2025", now)
	assert.False(t, result.OK, "no payment: result = %+v, want not-found", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "no payment: result = %+v, want not-found", result)
}
