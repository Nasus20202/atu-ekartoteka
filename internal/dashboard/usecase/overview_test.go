package usecase

import (
	"context"
	"errors"
	"testing"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

var errBoom = errors.New("boom")

func TestPaymentsOverviewPaths(t *testing.T) {
	ctx := context.Background()

	approved := newService(approvedUser(),
		fakeApartments{list: nil},
		&fakeCharges{},
		fakePayments{list: nil})
	// Empty apartment list still answers OK with an empty overview.
	if result := approved.PaymentsOverview(ctx, "u1", now); !result.OK || len(result.Data.Apartments) != 0 {
		t.Errorf("empty overview = %+v", result)
	}

	pendingUser := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	pending := newService(pendingUser, fakeApartments{}, &fakeCharges{}, fakePayments{})
	if result := pending.PaymentsOverview(ctx, "u2", now); result.OK || result.Code != CodeForbidden {
		t.Errorf("pending overview = %+v", result)
	}

	brokenUsers := newService(nil, fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenUsers.Users = fakeUsers{err: errBoom}
	if result := brokenUsers.PaymentsOverview(ctx, "u1", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken users overview = %+v", result)
	}

	brokenSettings := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenSettings.Settings = fakeSettings{err: errBoom}
	if result := brokenSettings.PaymentsOverview(ctx, "u1", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken settings overview = %+v", result)
	}

	brokenApts := newService(approvedUser(), fakeApartments{err: errBoom}, &fakeCharges{}, fakePayments{})
	if result := brokenApts.PaymentsOverview(ctx, "u1", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken apartments overview = %+v", result)
	}

	brokenPays := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{err: errBoom})
	if result := brokenPays.PaymentsOverview(ctx, "u1", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken payments overview = %+v", result)
	}
}

func TestPaymentDetailsPaths(t *testing.T) {
	ctx := context.Background()
	owned := tenant("a1", "1")
	payment := payment2025()

	happy := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{sums: sums2025()},
		fakePayments{byYear: &payment, years: []int{2025}})
	result := happy.PaymentDetails(ctx, "u1", "a1", "2025", now)
	if !result.OK || result.Data.Apartment.ID != "a1" || len(result.Data.PaymentYears) != 1 {
		t.Fatalf("details = %+v", result)
	}

	if result := happy.PaymentDetails(ctx, "u1", "a1", "not-a-year", now); result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("bad year = %+v", result)
	}
	if result := happy.PaymentDetails(ctx, "u1", "a1", "2010", now); result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("year before window = %+v", result)
	}

	noTenant := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{byYear: &payment})
	if result := noTenant.PaymentDetails(ctx, "u1", "a1", "2025", now); result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("unowned = %+v", result)
	}

	noPayment := newService(approvedUser(), fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	if result := noPayment.PaymentDetails(ctx, "u1", "a1", "2025", now); result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("missing payment = %+v", result)
	}

	brokenCharges := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{err: errBoom},
		fakePayments{byYear: &payment, years: []int{2025}})
	if result := brokenCharges.PaymentDetails(ctx, "u1", "a1", "2025", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken sums = %+v", result)
	}
}

func TestChargesOverviewAndApartmentChargesPaths(t *testing.T) {
	ctx := context.Background()
	owned := tenant("a1", "1")
	charge := charges.Charge{ID: "c1", ApartmentID: "a1", Period: "202506"}

	overview := newService(approvedUser(),
		fakeApartments{list: nil},
		&fakeCharges{userCharges: []charges.Charge{charge}},
		fakePayments{})
	if result := overview.ChargesOverview(ctx, "u1", now); !result.OK {
		t.Errorf("charges overview = %+v", result)
	}

	brokenCharges := newService(approvedUser(),
		fakeApartments{},
		&fakeCharges{err: errBoom},
		fakePayments{})
	if result := brokenCharges.ChargesOverview(ctx, "u1", now); result.OK || result.Code != sharedusecase.CodeFailed {
		t.Errorf("broken charges overview = %+v", result)
	}

	detail := newService(approvedUser(),
		fakeApartments{owned: &owned},
		&fakeCharges{aptCharges: []charges.Charge{charge}},
		fakePayments{})
	if result := detail.ApartmentCharges(ctx, "u1", "a1", now); !result.OK || len(result.Data.Charges) != 1 {
		t.Errorf("apartment charges = %+v", result)
	}

	unowned := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	if result := unowned.ApartmentCharges(ctx, "u1", "apt-404", now); result.OK || result.Code != sharedusecase.CodeNotFound {
		t.Errorf("unowned charges = %+v", result)
	}

	pendingUser := &users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending}
	pending := newService(pendingUser, fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	if result := pending.ApartmentCharges(ctx, "u2", "a1", now); result.OK || result.Code != CodeForbidden {
		t.Errorf("pending charges = %+v", result)
	}
}

func TestContextAndChargeTotalsFailures(t *testing.T) {
	ctx := context.Background()

	brokenSettings := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	brokenSettings.Settings = fakeSettings{err: errBoom}
	if r := brokenSettings.Context(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("context = %+v", r)
	}
	if r := brokenSettings.ChargeTotals(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("charge totals settings = %+v", r)
	}

	brokenTotals := newService(approvedUser(), fakeApartments{}, &fakeCharges{err: errBoom}, fakePayments{})
	if r := brokenTotals.ChargeTotals(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("charge totals = %+v", r)
	}

	okService := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
	if r := okService.Context(ctx, "u1", now); !r.OK || r.Data.UserID != "u1" {
		t.Errorf("context ok = %+v", r)
	}
	if r := okService.ChargeTotals(ctx, "u1", now); !r.OK {
		t.Errorf("charge totals ok = %+v", r)
	}
}

func TestPaymentsOverviewAndDetailsFailureStages(t *testing.T) {
	ctx := context.Background()
	owned := tenant("a1", "1")
	payment := payment2025()

	// Apartments listing fails inside the concurrent fetch.
	svc := newService(approvedUser(), fakeApartments{err: errBoom}, &fakeCharges{}, fakePayments{})
	if r := svc.PaymentsOverview(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("apartments failure = %+v", r)
	}
	// Payments listing fails the same way.
	svc = newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{err: errBoom})
	if r := svc.PaymentsOverview(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("payments failure = %+v", r)
	}
	// Derivation sums fail after the fetch.
	svc = newService(approvedUser(),
		fakeApartments{list: []apartmentsstore.TenantApartment{tenant("a1", "1")}},
		&fakeCharges{err: errBoom},
		fakePayments{list: []payments.Payment{payment}})
	if r := svc.PaymentsOverview(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("derive failure = %+v", r)
	}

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
	if r := pendingSvc.PaymentDetails(ctx, "u2", "a1", "2025", now); r.OK || r.Code != CodeForbidden {
		t.Errorf("pending details = %+v", r)
	}

	for name, mutate := range detailCases {
		svc := newService(approvedUser(),
			fakeApartments{owned: &owned},
			&fakeCharges{sums: sums2025()},
			fakePayments{byYear: &payment, years: []int{2025}})
		mutate(svc)
		if r := svc.PaymentDetails(ctx, "u1", "a1", "2025", now); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("%s: %+v, want failed", name, r)
		}
	}
}

func TestChargesOverviewAndApartmentChargesStages(t *testing.T) {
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
		if r := svc.ChargesOverview(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("overview %s: %+v, want failed", name, r)
		}
		if r := svc.ApartmentCharges(ctx, "u1", "a1", now); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("apartment charges %s: %+v, want failed", name, r)
		}
	}

	// Pending accounts are forbidden on both flows.
	pendingSvc := newService(&users.User{ID: "u2", Role: users.RoleTenant, Status: users.StatusPending},
		fakeApartments{owned: &owned}, &fakeCharges{}, fakePayments{})
	if r := pendingSvc.ChargesOverview(ctx, "u2", now); r.OK || r.Code != CodeForbidden {
		t.Errorf("pending overview = %+v", r)
	}
	if r := pendingSvc.ApartmentCharges(ctx, "u2", "a1", now); r.OK || r.Code != CodeForbidden {
		t.Errorf("pending apartment charges = %+v", r)
	}

	// The apartment charges listing itself fails.
	svc := newService(approvedUser(), fakeApartments{owned: &owned}, &fakeCharges{err: errBoom}, fakePayments{})
	if r := svc.ApartmentCharges(ctx, "u1", "a1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("charges listing = %+v", r)
	}
	_ = charge
}

func TestMonthlyChargesAndDashboardUserStages(t *testing.T) {
	ctx := context.Background()

	cases := map[string]func(*Service){
		"settings":   func(s *Service) { s.Settings = fakeSettings{err: errBoom} },
		"apartments": func(s *Service) { s.Apartments = fakeApartments{err: errBoom} },
		"sums":       func(s *Service) { s.Charges = &fakeCharges{err: errBoom} },
	}
	for name, mutate := range cases {
		svc := newService(approvedUser(), fakeApartments{}, &fakeCharges{}, fakePayments{})
		mutate(svc)
		if r := svc.MonthlyCharges(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("monthly %s: %+v, want failed", name, r)
		}
		// DashboardUser reads through the same fakes in parallel; the
		// settings failure surfaces from contextOf, the rest from RunAll.
		// (Its derive step needs a payment present, covered below.)
		if name != "sums" {
			if r := svc.DashboardUser(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
				t.Errorf("dashboard user %s: %+v, want failed", name, r)
			}
		}
	}

	// derive() failing inside DashboardUser (charge sums) also fails it,
	// but only once there is a payment to derive.
	svc := newService(approvedUser(),
		fakeApartments{list: []apartmentsstore.TenantApartment{tenant("a1", "1")}},
		&fakeCharges{err: errBoom},
		fakePayments{list: []payments.Payment{payment2025()}})
	if r := svc.DashboardUser(ctx, "u1", now); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("dashboard user derive = %+v, want failed", r)
	}
}
