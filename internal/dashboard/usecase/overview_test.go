package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var errBoom = errors.New("boom")

func TestPaymentsOverviewPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	approved := newService(approvedUser(),
		fakeApartments{list: nil},
		&fakeCharges{},
		fakePayments{list: nil})
	// Empty apartment list still answers OK with an empty overview.
	result := approved.PaymentsOverview(ctx, "u1", now)
	assert.True(t, result.OK, "empty overview = %+v", result)
	assert.Equal(t, 0, len(result.Data.Apartments), "empty overview = %+v", result)

	pendingUser := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	pending := newService(pendingUser, fakeApartments{}, &fakeCharges{}, fakePayments{})
	result = pending.PaymentsOverview(ctx, "u2", now)
	assert.False(t, result.OK, "pending overview = %+v", result)
	assert.Equal(t, CodeForbidden, result.Code, "pending overview = %+v", result)

	brokenUsers := newService(nil, fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenUsers.Users = fakeUsers{err: errBoom}
	result = brokenUsers.PaymentsOverview(ctx, "u1", now)
	assert.False(t, result.OK, "broken users overview = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken users overview = %+v", result)

	brokenSettings := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenSettings.Settings = fakeSettings{err: errBoom}
	result = brokenSettings.PaymentsOverview(ctx, "u1", now)
	assert.False(t, result.OK, "broken settings overview = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken settings overview = %+v", result)

	brokenApts := newService(approvedUser(), fakeApartments{err: errBoom}, &fakeCharges{}, fakePayments{})
	result = brokenApts.PaymentsOverview(ctx, "u1", now)
	assert.False(t, result.OK, "broken apartments overview = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken apartments overview = %+v", result)

	brokenPays := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{err: errBoom})
	result = brokenPays.PaymentsOverview(ctx, "u1", now)
	assert.False(t, result.OK, "broken payments overview = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken payments overview = %+v", result)
}

func TestPaymentDetailsPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	owned := tenant("a1", "1")
	payment := payment2025()

	happy := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{sums: sums2025()},
		fakePayments{byYear: &payment, years: []int{2025}})
	result := happy.PaymentDetails(ctx, "u1", "a1", "2025", now)
	require.True(t, result.OK, "details = %+v", result)
	require.Equal(t, "a1", result.Data.Apartment.ID, "details = %+v", result)
	require.Equal(t, 1, len(result.Data.PaymentYears), "details = %+v", result)

	result = happy.PaymentDetails(ctx, "u1", "a1", "not-a-year", now)
	assert.False(t, result.OK, "bad year = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "bad year = %+v", result)
	result = happy.PaymentDetails(ctx, "u1", "a1", "2010", now)
	assert.False(t, result.OK, "year before window = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "year before window = %+v", result)

	noTenant := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{byYear: &payment})
	result = noTenant.PaymentDetails(ctx, "u1", "a1", "2025", now)
	assert.False(t, result.OK, "unowned = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "unowned = %+v", result)

	noPayment := newService(approvedUser(), fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	result = noPayment.PaymentDetails(ctx, "u1", "a1", "2025", now)
	assert.False(t, result.OK, "missing payment = %+v", result)
	assert.Equal(t, sharedusecase.CodeNotFound, result.Code, "missing payment = %+v", result)

	brokenCharges := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{err: errBoom},
		fakePayments{byYear: &payment, years: []int{2025}})
	result = brokenCharges.PaymentDetails(ctx, "u1", "a1", "2025", now)
	assert.False(t, result.OK, "broken sums = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken sums = %+v", result)
}

func TestChargesOverviewAndApartmentChargesPaths(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	owned := tenant("a1", "1")
	charge := charges.Charge{ID: "c1", ApartmentID: "a1", Period: "202506"}

	overview := newService(approvedUser(),
		fakeApartments{list: nil},
		&fakeCharges{userCharges: []charges.Charge{charge}},
		fakePayments{})
	result := overview.ChargesOverview(ctx, "u1", now)
	assert.True(t, result.OK, "charges overview = %+v", result)

	brokenCharges := newService(approvedUser(),
		fakeApartments{},
		&fakeCharges{err: errBoom},
		fakePayments{})
	result = brokenCharges.ChargesOverview(ctx, "u1", now)
	assert.False(t, result.OK, "broken charges overview = %+v", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "broken charges overview = %+v", result)

	detail := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{aptCharges: []charges.Charge{charge}},
		fakePayments{})
	result2 := detail.ApartmentCharges(ctx, "u1", "a1", now)
	assert.True(t, result2.OK, "apartment charges = %+v", result2)
	assert.Equal(t, 1, len(result2.Data.Charges), "apartment charges = %+v", result2)

	unowned := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	result22 := unowned.ApartmentCharges(ctx, "u1", "apt-404", now)
	assert.False(t, result22.OK, "unowned charges = %+v", result22)
	assert.Equal(t, sharedusecase.CodeNotFound, result22.Code, "unowned charges = %+v", result22)

	pendingUser := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	pending := newService(pendingUser, fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	result222 := pending.ApartmentCharges(ctx, "u2", "a1", now)
	assert.False(t, result222.OK, "pending charges = %+v", result222)
	assert.Equal(t, CodeForbidden, result222.Code, "pending charges = %+v", result222)
}

func TestContextAndChargeTotalsFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	brokenSettings := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenSettings.Settings = fakeSettings{err: errBoom}
	r := brokenSettings.Context(ctx, "u1", now)
	assert.False(t, r.OK, "context = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "context = %+v", r)
	r2 := brokenSettings.ChargeTotals(ctx, "u1", now)
	assert.False(t, r2.OK, "charge totals settings = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "charge totals settings = %+v", r2)

	brokenTotals := newService(approvedUser(), fakeApartments{}, &fakeCharges{err: errBoom}, fakePayments{})
	r22 := brokenTotals.ChargeTotals(ctx, "u1", now)
	assert.False(t, r22.OK, "charge totals = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "charge totals = %+v", r22)

	okService := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	r = okService.Context(ctx, "u1", now)
	assert.True(t, r.OK, "context ok = %+v", r)
	assert.Equal(t, "u1", r.Data.UserID, "context ok = %+v", r)
	r222 := okService.ChargeTotals(ctx, "u1", now)
	assert.True(t, r222.OK, "charge totals ok = %+v", r222)
}

func TestPaymentsOverviewAndDetailsFailureStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	owned := tenant("a1", "1")
	payment := payment2025()

	// Apartments listing fails inside the concurrent fetch.
	svc := newService(approvedUser(), fakeApartments{err: errBoom}, &fakeCharges{}, fakePayments{})
	r := svc.PaymentsOverview(ctx, "u1", now)
	assert.False(t, r.OK, "apartments failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "apartments failure = %+v", r)
	// Payments listing fails the same way.
	svc = newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{err: errBoom})
	r = svc.PaymentsOverview(ctx, "u1", now)
	assert.False(t, r.OK, "payments failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "payments failure = %+v", r)
	// Derivation sums fail after the fetch.
	svc = newService(approvedUser(),
		fakeApartments{list: []apartmentsstore.TenantApartment{tenant("a1", "1")}},
		&fakeCharges{err: errBoom},
		fakePayments{list: []payments.Payment{payment}})
	r = svc.PaymentsOverview(ctx, "u1", now)
	assert.False(t, r.OK, "derive failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "derive failure = %+v", r)

	// PaymentDetails stages.
	detailCases := map[string]func(*Service){
		"user lookup":    func(s *Service) { s.Users = fakeUsers{err: errBoom} },
		"settings":       func(s *Service) { s.Settings = fakeSettings{err: errBoom} },
		"owned lookup":   func(s *Service) { s.Apartments = fakeApartments{err: errBoom} },
		"payment lookup": func(s *Service) { s.Payments = fakePayments{err: errBoom} },
		"sums":           func(s *Service) { s.Charges = &fakeCharges{err: errBoom, sums: sums2025()} },
	}
	// A pending account is forbidden (not failed) here too.
	pendingSvc := newService(&users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending},
		fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	r2222 := pendingSvc.PaymentDetails(ctx, "u2", "a1", "2025", now)
	assert.False(t, r2222.OK, "pending details = %+v", r2222)
	assert.Equal(t, CodeForbidden, r2222.Code, "pending details = %+v", r2222)

	for name, mutate := range detailCases {
		svc := newService(approvedUser(),
			fakeApartments{owned: &owned},
			&fakeCharges{sums: sums2025()},
			fakePayments{byYear: &payment, years: []int{2025}})
		mutate(svc)
		r := svc.PaymentDetails(ctx, "u1", "a1", "2025", now)
		assert.False(t, r.OK, "%s: %+v, want failed", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "%s: %+v, want failed", name, r)
	}
}

func TestChargesOverviewAndApartmentChargesStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	owned := tenant("a1", "1")
	charge := charges.Charge{ID: "c1", ApartmentID: "a1", Period: "202506"}

	cases := map[string]func(*Service){
		"user lookup": func(s *Service) { s.Users = fakeUsers{err: errBoom} },
		"settings":    func(s *Service) { s.Settings = fakeSettings{err: errBoom} },
		"apartments":  func(s *Service) { s.Apartments = fakeApartments{err: errBoom} },
		"charges":     func(s *Service) { s.Charges = &fakeCharges{err: errBoom} },
	}
	for name, mutate := range cases {
		svc := newService(approvedUser(), fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
		mutate(svc)
		r := svc.ChargesOverview(ctx, "u1", now)
		assert.False(t, r.OK, "overview %s: %+v, want failed", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "overview %s: %+v, want failed", name, r)
		r22222 := svc.ApartmentCharges(ctx, "u1", "a1", now)
		assert.False(t, r22222.OK, "apartment charges %s: %+v, want failed", name, r22222)
		assert.Equal(t, sharedusecase.CodeFailed, r22222.Code, "apartment charges %s: %+v, want failed", name, r22222)
	}

	// Pending accounts are forbidden on both flows.
	pendingSvc := newService(&users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending},
		fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	r := pendingSvc.ChargesOverview(ctx, "u2", now)
	assert.False(t, r.OK, "pending overview = %+v", r)
	assert.Equal(t, CodeForbidden, r.Code, "pending overview = %+v", r)
	r222222 := pendingSvc.ApartmentCharges(ctx, "u2", "a1", now)
	assert.False(t, r222222.OK, "pending apartment charges = %+v", r222222)
	assert.Equal(t, CodeForbidden, r222222.Code, "pending apartment charges = %+v", r222222)

	// The apartment charges listing itself fails.
	svc := newService(approvedUser(), fakeApartments{owned: &owned}, &fakeCharges{err: errBoom}, fakePayments{})
	r2222222 := svc.ApartmentCharges(ctx, "u1", "a1", now)
	assert.False(t, r2222222.OK, "charges listing = %+v", r2222222)
	assert.Equal(t, sharedusecase.CodeFailed, r2222222.Code, "charges listing = %+v", r2222222)
	_ = charge
}

func TestMonthlyChargesAndDashboardUserStages(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	cases := map[string]func(*Service){
		"settings":   func(s *Service) { s.Settings = fakeSettings{err: errBoom} },
		"apartments": func(s *Service) { s.Apartments = fakeApartments{err: errBoom} },
		"sums":       func(s *Service) { s.Charges = &fakeCharges{err: errBoom} },
	}
	for name, mutate := range cases {
		svc := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
		mutate(svc)
		r := svc.MonthlyCharges(ctx, "u1", now)
		assert.False(t, r.OK, "monthly %s: %+v, want failed", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "monthly %s: %+v, want failed", name, r)
		// DashboardUser reads through the same fakes in parallel; the
		// settings failure surfaces from contextOf, the rest from RunAll.
		// (Its derive step needs a payment present, covered below.)
		if name != "sums" {
			r := svc.DashboardUser(ctx, "u1", now)
			assert.False(t, r.OK, "dashboard user %s: %+v, want failed", name, r)
			assert.Equal(t, sharedusecase.CodeFailed, r.Code, "dashboard user %s: %+v, want failed", name, r)
		}
	}

	// derive() failing inside DashboardUser (charge sums) also fails it,
	// but only once there is a payment to derive.
	svc := newService(approvedUser(),
		fakeApartments{list: []apartmentsstore.TenantApartment{tenant("a1", "1")}},
		&fakeCharges{err: errBoom},
		fakePayments{list: []payments.Payment{payment2025()}})
	r := svc.DashboardUser(ctx, "u1", now)
	assert.False(t, r.OK, "dashboard user derive = %+v, want failed", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "dashboard user derive = %+v, want failed", r)
}
