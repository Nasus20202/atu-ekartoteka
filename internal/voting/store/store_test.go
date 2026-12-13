package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var now = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func TestCountAwaiting(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	for _, user := range []string{"u", "other"} {
		exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ($1, $1 || '@example.com', now())`, user)
	}
	for _, hoa := range []string{"h1", "h2", "foreign"} {
		exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ($1, $1, $1, now())`, hoa)
	}
	apartment := `INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, '1', $2, $3, $4, $1, $1, now())`
	exec(apartment, "a1", "h1", "u", true)
	exec(apartment, "a2", "h1", "u", true)
	exec(apartment, "inactive", "h2", "u", false)
	exec(apartment, "b1", "h2", "u", true)
	exec(apartment, "f1", "foreign", "other", true)
	voting := `INSERT INTO "Voting" (id, "hoaId", title, status, "endsAt", "updatedAt") VALUES ($1, $2, $1, $3, $4, now())`
	deadline := now.Add(time.Millisecond)
	passed := now
	exec(voting, "open", "h1", "ACTIVE", nil)         // a2 has not voted
	exec(voting, "done", "h1", "ACTIVE", &deadline)   // both voted
	exec(voting, "due", "h2", "ACTIVE", &deadline)    // b1 has not voted, deadline ahead
	exec(voting, "late", "h2", "ACTIVE", &passed)     // deadline reached
	exec(voting, "closed", "h1", "CLOSED", nil)       // not active
	exec(voting, "draft", "h1", "DRAFT", nil)         // not active
	exec(voting, "foreign", "foreign", "ACTIVE", nil) // not the user's HOA
	ballot := `INSERT INTO "VotingBallot" (id, "votingId", "apartmentId", "userId") VALUES ($1 || $2, $1, $2, $3)`
	exec(ballot, "open", "a1", "u")
	exec(ballot, "done", "a1", "u")
	exec(ballot, "done", "a2", nil) // entered by an admin at a meeting
	exec(ballot, "due", "inactive", "u")

	s := store.NewVotings(db)
	count, err := s.CountAwaiting(ctx, "u", now.Add(500*time.Microsecond))
	require.NoError(t, err, "count = %d %v, want 2 (open, due)", count, err)
	assert.Equal(t, 2, count, "count = %d %v, want 2 (open, due)", count, err)
	count, _ = s.CountAwaiting(ctx, "other", now)
	assert.Equal(t, 1, count, "other = %d, want 1 (foreign)", count)
	count, _ = s.CountAwaiting(ctx, "nobody", now)
	assert.Equal(t, 0, count, "nobody = %d", count)
}
