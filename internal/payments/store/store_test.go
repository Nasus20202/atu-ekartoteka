package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestPaymentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err)
	require.Equal(t, 2, len(list), "list = %+v, want 2025, 2024", list)
	require.Equal(t, 2025, list[0].Year, "list = %+v, want 2025, 2024", list)
	require.Equal(t, 2024, list[1].Year, "list = %+v, want 2025, 2024", list)
	assert.Equal(t, "50", list[0].Payments[0].String(), "payment = %+v", list[0])
	assert.Equal(t, "100", list[0].OpeningBalance.String(), "payment = %+v", list[0])

	one, err := s.FindApartmentPaymentByYear(ctx, "a1", "u", 2025)
	assert.NoError(t, err, "by year = %+v err = %v", one, err)
	assert.NotNil(t, one, "by year = %+v err = %v", one, err)
	assert.Equal(t, "p2025", one.ID, "by year = %+v err = %v", one, err)
	foreign, err := s.FindApartmentPaymentByYear(ctx, "foreign", "u", 2025)
	assert.NoError(t, err, "foreign = %+v err = %v, want nil", foreign, err)
	assert.Nil(t, foreign, "foreign = %+v err = %v, want nil", foreign, err)

	years, err := s.ListApartmentPaymentYears(ctx, "a1", "u", 2024)
	assert.NoError(t, err, "years = %v err = %v", years, err)
	assert.Equal(t, 2, len(years), "years = %v err = %v", years, err)
	assert.Equal(t, 2025, years[0], "years = %v err = %v", years, err)
	assert.Equal(t, 2024, years[1], "years = %v err = %v", years, err)
}

func TestListAllApartmentPaymentsIgnoresWindow(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err)
	require.Equal(t, 3, len(list), "all payments = %+v, want newest first without window", list)
	require.Equal(t, 2026, list[0].Year, "all payments = %+v, want newest first without window", list)
	require.Equal(t, 2019, list[2].Year, "all payments = %+v, want newest first without window", list)
	none, err := s.ListAllApartmentPayments(ctx, "missing")
	assert.NoError(t, err, "missing apartment = %+v %v", none, err)
	assert.Equal(t, 0, len(none), "missing apartment = %+v %v", none, err)
}

func TestPaymentQueriesFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewPayments(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := s.ListUserPayments(ctx, "u", 2024)
	assert.NotNil(t, err, "ListUserPayments must fail")
	_, err = s.FindApartmentPaymentByYear(ctx, "a1", "u", 2025)
	assert.NotNil(t, err, "FindApartmentPaymentByYear must fail")
	_, err = s.ListApartmentPaymentYears(ctx, "a1", "u", 2024)
	assert.NotNil(t, err, "ListApartmentPaymentYears must fail")
	_, err = s.ListAllApartmentPayments(ctx, "a1")
	assert.NotNil(t, err, "ListAllApartmentPayments must fail")
}
