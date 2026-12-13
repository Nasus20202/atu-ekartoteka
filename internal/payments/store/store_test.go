package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestPaymentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now()), ('other', 'o@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, 'h1', $3, true, $1, $1, now())`
	exec(apartment, "a1", "1", "u")
	exec(apartment, "foreign", "2", "other")
	payment := `INSERT INTO "Payment" (id, "apartmentId", year, "dateFrom", "dateTo", "openingBalance", "closingBalance", "januaryPayments", "updatedAt")
		VALUES ($1, $2, $3, '2025-01-01', '2025-12-31', 100, 0, 50, now())`
	exec(payment, "p2025", "a1", 2025)
	exec(payment, "p2024", "a1", 2024)
	exec(payment, "p2020", "a1", 2020)
	exec(payment, "pf", "foreign", 2025)

	s := store.NewPayments(db)
	list, err := s.ListUserPayments(ctx, "u", 2024)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Year != 2025 || list[1].Year != 2024 {
		t.Fatalf("list = %+v, want 2025, 2024", list)
	}
	if list[0].Payments[0].String() != "50" || list[0].OpeningBalance.String() != "100" {
		t.Errorf("payment = %+v", list[0])
	}

	one, err := s.FindApartmentPaymentByYear(ctx, "a1", "u", 2025)
	if err != nil || one == nil || one.ID != "p2025" {
		t.Errorf("by year = %+v err = %v", one, err)
	}
	foreign, err := s.FindApartmentPaymentByYear(ctx, "foreign", "u", 2025)
	if err != nil || foreign != nil {
		t.Errorf("foreign = %+v err = %v, want nil", foreign, err)
	}

	years, err := s.ListApartmentPaymentYears(ctx, "a1", "u", 2024)
	if err != nil || len(years) != 2 || years[0] != 2025 || years[1] != 2024 {
		t.Errorf("years = %v err = %v", years, err)
	}
}

func TestListAllApartmentPaymentsIgnoresWindow(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('a1', '1', 'h1', 'u', true, 'a1', 'a1', now())`)
	payment := `INSERT INTO "Payment" (id, "apartmentId", year, "dateFrom", "dateTo", "openingBalance", "closingBalance", "januaryPayments", "updatedAt")
		VALUES ($1, 'a1', $2, '2025-01-01', '2025-12-31', 100, 0, 50, now())`
	exec(payment, "p2026", 2026)
	exec(payment, "p2019", 2019)
	exec(payment, "p2025", 2025)

	s := store.NewPayments(db)
	list, err := s.ListAllApartmentPayments(ctx, "a1")
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 || list[0].Year != 2026 || list[2].Year != 2019 {
		t.Fatalf("all payments = %+v, want newest first without window", list)
	}
	if none, err := s.ListAllApartmentPayments(ctx, "missing"); err != nil || len(none) != 0 {
		t.Errorf("missing apartment = %+v %v", none, err)
	}
}

func TestPaymentQueriesFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewPayments(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := s.ListUserPayments(ctx, "u", 2024); err == nil {
		t.Error("ListUserPayments must fail")
	}
	if _, err := s.FindApartmentPaymentByYear(ctx, "a1", "u", 2025); err == nil {
		t.Error("FindApartmentPaymentByYear must fail")
	}
	if _, err := s.ListApartmentPaymentYears(ctx, "a1", "u", 2024); err == nil {
		t.Error("ListApartmentPaymentYears must fail")
	}
	if _, err := s.ListAllApartmentPayments(ctx, "a1"); err == nil {
		t.Error("ListAllApartmentPayments must fail")
	}
}
