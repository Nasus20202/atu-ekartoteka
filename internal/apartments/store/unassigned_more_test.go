package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestUnassignedListingsAndMissingNotices(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'taken@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', now()), ('h2', 'h2', 'HOA Two', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, email, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $1, $2, $3, $4, true, $1, $1, now())`
	exec(apartment, "free-taken", "taken@example.com", "h1", nil)
	exec(apartment, "free-new", "new@example.com", "h1", nil)
	exec(apartment, "free-h2", "other@example.com", "h2", nil)
	exec(apartment, "assigned", "taken@example.com", "h1", "u1")

	s := store.NewApartments(db)

	// Assignable mode: unassigned apartments whose email has an account.
	rows, err := s.ListUnassignedApartments(ctx, []string{"h1"}, []string{"taken@example.com"}, true)
	require.NoError(t, err, "assignable = %+v err=%v", rows, err)
	require.Equal(t, 1, len(rows), "assignable = %+v err=%v", rows, err)
	require.Equal(t, "free-taken", rows[0].ID, "assignable = %+v err=%v", rows, err)
	// Creatable mode: unassigned apartments whose email has no account.
	rows, err = s.ListUnassignedApartments(ctx, []string{"h1"}, []string{"taken@example.com"}, false)
	require.NoError(t, err, "creatable = %+v err=%v", rows, err)
	require.Equal(t, 1, len(rows), "creatable = %+v err=%v", rows, err)
	require.Equal(t, "free-new", rows[0].ID, "creatable = %+v err=%v", rows, err)
	// Nil slices are treated as empty, not as a SQL error.
	rows, err = s.ListUnassignedApartments(ctx, nil, nil, true)
	assert.NoError(t, err, "nil lists = %+v %v", rows, err)
	assert.Equal(t, 0, len(rows), "nil lists = %+v %v", rows, err)

	ids, total, err := s.HoaIDsWithUnassigned(ctx, []string{"taken@example.com"}, true, 1, 0)
	assert.NoError(t, err, "hoa ids assignable = %v total=%d err=%v", ids, total, err)
	assert.Equal(t, int64(1), total, "hoa ids assignable = %v total=%d err=%v", ids, total, err)
	assert.Equal(t, 1, len(ids), "hoa ids assignable = %v total=%d err=%v", ids, total, err)
	assert.Equal(t, "h1", ids[0], "hoa ids assignable = %v total=%d err=%v", ids, total, err)
	ids, total, err = s.HoaIDsWithUnassigned(ctx, nil, false, 1, 1)
	assert.NoError(t, err, "hoa ids page 2 = %v total=%d err=%v, want the second HOA", ids, total, err)
	assert.Equal(t, int64(2), total, "hoa ids page 2 = %v total=%d err=%v, want the second HOA", ids, total, err)
	assert.Equal(t, 1, len(ids), "hoa ids page 2 = %v total=%d err=%v, want the second HOA", ids, total, err)

	keys, err := s.AssignedAddressKeysOf(ctx, []string{"h1"})
	assert.NoError(t, err, "address keys = %+v err=%v", keys, err)
	assert.Equal(t, 1, len(keys), "address keys = %+v err=%v", keys, err)
	assert.Equal(t, "h1", keys[0].HoaID, "address keys = %+v err=%v", keys, err)
	keys, err = s.AssignedAddressKeysOf(ctx, nil)
	assert.NoError(t, err, "nil hoa keys = %+v %v", keys, err)
	assert.Equal(t, 0, len(keys), "nil hoa keys = %+v %v", keys, err)

	// Missing records read as nil, not errors.
	notice, err := s.FindHoaNotice(ctx, "missing")
	assert.NoError(t, err, "missing notice = %+v %v", notice, err)
	assert.Nil(t, notice, "missing notice = %+v %v", notice, err)
	found, err := s.FindAdminApartment(ctx, "missing")
	assert.NoError(t, err, "missing apartment = %+v %v", found, err)
	assert.Nil(t, found, "missing apartment = %+v %v", found, err)
}
