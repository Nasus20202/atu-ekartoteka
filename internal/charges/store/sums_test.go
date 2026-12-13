package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestMonthlyChargeSumsOnWindows(t *testing.T) {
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
	charge := `INSERT INTO "Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ($1, 1, 'a1', '2025-01-01', '2025-01-31', $2, 'Woda', 1, 'm3', 10, 10, now())`
	exec(charge, "c1", "202501")
	exec(charge, "c2", "202502")
	exec(charge, "c3", "202503")

	s := store.NewCharges(db)
	to := "202502"
	sums, err := s.MonthlyChargeSumsOn(ctx, db.Writer(), []string{"a1"}, "202501", &to)
	require.NoError(t, err)
	assert.Equal(t, 2, len(sums["a1"]), "windowed sums = %+v", sums)
	assert.Equal(t, "10", sums["a1"]["202501"].String(), "windowed sums = %+v", sums)
	assert.NotEqual(t, false, sums["a1"]["202503"].IsZero(), "windowed sums = %+v", sums)
	sums, err = s.MonthlyChargeSumsOn(ctx, db.Writer(), []string{"a1"}, "202501", nil)
	assert.NoError(t, err, "open sums = %+v err = %v", sums, err)
	assert.Equal(t, 3, len(sums["a1"]), "open sums = %+v err = %v", sums, err)
	sums, err = s.MonthlyChargeSumsOn(ctx, db.Writer(), nil, "202501", nil)
	assert.NoError(t, err, "no apartments = %+v %v", sums, err)
	assert.Equal(t, 0, len(sums), "no apartments = %+v %v", sums, err)
}
