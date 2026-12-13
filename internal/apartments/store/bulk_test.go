package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestBulkAssignmentQueries(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'u1@example.com', now()), ('u2', 'u2@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, email, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $1, $2, $3, 'h1', $4, true, $1, $1, now())`
	exec(apartment, "a1", "x@example.com", "X", nil)
	exec(apartment, "a2", "y@example.com", "Y", "u1")
	exec(apartment, "a3", nil, "Z", nil)
	exec(apartment, "a5", "w@example.com", "W", nil)

	s := store.NewApartments(db)
	availability, err := s.Availability(ctx, []string{"a1", "a2", "a3", "missing"}, "u2")
	assert.NoError(t, err, "availability = %+v err=%v, want found 3 occupied 1", availability, err)
	assert.Equal(t, 3, availability.Found, "availability = %+v err=%v, want found 3 occupied 1", availability, err)
	assert.Equal(t, 1, availability.OccupiedByOthers, "availability = %+v err=%v, want found 3 occupied 1", availability, err)
	own, err := s.Availability(ctx, []string{"a2"}, "u1")
	assert.NoError(t, err, "own availability = %+v err=%v, want found 1 occupied 0", own, err)
	assert.Equal(t, 1, own.Found, "own availability = %+v err=%v, want found 1 occupied 0", own, err)
	assert.Equal(t, 0, own.OccupiedByOthers, "own availability = %+v err=%v, want found 1 occupied 0", own, err)

	unassigned, err := s.ListUnassignedByIDs(ctx, []string{"a1", "a2", "a3", "a5"})
	require.NoError(t, err, "unassigned = %+v err=%v, want a1 and a5", unassigned, err)
	require.Equal(t, 2, len(unassigned), "unassigned = %+v err=%v, want a1 and a5", unassigned, err)
	require.Equal(t, "a1", unassigned[0].ID, "unassigned = %+v err=%v, want a1 and a5", unassigned, err)
	require.Equal(t, "a5", unassigned[1].ID, "unassigned = %+v err=%v, want a1 and a5", unassigned, err)
	assert.NotNil(t, unassigned[0].Email, "a1 = %+v", unassigned[0])
	assert.Equal(t, "x@example.com", *unassigned[0].Email, "a1 = %+v", unassigned[0])
	assert.NotNil(t, unassigned[0].Owner, "a1 = %+v", unassigned[0])
	assert.Equal(t, "X", *unassigned[0].Owner, "a1 = %+v", unassigned[0])

	count, err := s.AssignUnassigned(ctx, "u2", []string{"a1", "a2", "a5"}, time.Now())
	require.NoError(t, err, "assign count = %d err=%v, want 2 (a2 is taken)", count, err)
	require.Equal(t, int64(2), count, "assign count = %d err=%v, want 2 (a2 is taken)", count, err)
	count, err = s.AssignUnassigned(ctx, "u2", []string{"a1", "a5"}, time.Now())
	assert.NoError(t, err, "second assign = %d err=%v, want 0", count, err)
	assert.Equal(t, int64(0), count, "second assign = %d err=%v, want 0", count, err)
}
