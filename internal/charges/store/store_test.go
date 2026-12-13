package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestChargeQueries(t *testing.T) {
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
	exec(apartment, "a2", "2", "u")
	exec(apartment, "foreign", "3", "other")
	charge := `INSERT INTO "Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ($1, $2, $3, '2026-02-01', '2026-02-28', $4, 'x', 1, 'szt', $5, $5, now())`
	exec(charge, "c1", 2, "a1", "202602", 20)
	exec(charge, "c2", 1, "a1", "202602", 10)
	exec(charge, "c3", 1, "a1", "202603", 5)
	exec(charge, "c4", 1, "a2", "202602", 7)
	exec(charge, "c5", 1, "a1", "202312", 99) // before the window
	exec(charge, "c6", 1, "foreign", "202602", 1000)

	s := store.NewCharges(db)
	totals, err := s.TotalsByPeriod(ctx, "u", "202401", []string{"202602", "202603"})
	require.NoError(t, err)
	assert.Equal(t, 3, totals["202602"].Count, "202602 total = %+v, want count 3 total 37", totals["202602"])
	assert.Equal(t, "37", totals["202602"].Total.String(), "202602 total = %+v, want count 3 total 37", totals["202602"])
	assert.Equal(t, 1, totals["202603"].Count, "202603 total = %+v", totals["202603"])
	assert.Equal(t, "5", totals["202603"].Total.String(), "202603 total = %+v", totals["202603"])

	sums, err := s.MonthlyChargeSums(ctx, []string{"a1", "a2"}, "202401", nil)
	require.NoError(t, err)
	assert.Equal(t, "30", sums["a1"]["202602"].String(), "sums = %+v", sums)
	assert.Equal(t, "7", sums["a2"]["202602"].String(), "sums = %+v", sums)
	_, ok := sums["a1"]["202312"]
	assert.False(t, ok, "sums include out-of-window period: %+v", sums["a1"])

	list, err := s.ListUserCharges(ctx, "u", "202401", "202603")
	require.NoError(t, err)
	assert.Equal(t, 4, len(list), "user charges order = %+v, want period desc, line asc per apartment", list)
	assert.Equal(t, "c3", list[0].ID, "user charges order = %+v, want period desc, line asc per apartment", list)
	assert.Equal(t, "c2", list[1].ID, "user charges order = %+v, want period desc, line asc per apartment", list)
	assert.Equal(t, "c1", list[2].ID, "user charges order = %+v, want period desc, line asc per apartment", list)
	assert.Equal(t, "c4", list[3].ID, "user charges order = %+v, want period desc, line asc per apartment", list)

	one, err := s.ListApartmentCharges(ctx, "a1", "202401", "202603")
	assert.NoError(t, err, "apartment charges = %+v err = %v", one, err)
	assert.Equal(t, 3, len(one), "apartment charges = %+v err = %v", one, err)
	assert.Equal(t, "c3", one[0].ID, "apartment charges = %+v err = %v", one, err)
}
