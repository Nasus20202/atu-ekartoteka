package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/system/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestAdminExists(t *testing.T) {
	db := dbtest.Shared(t)
	ctx := context.Background()
	queries := store.NewReads(db.DB)
	insert := `INSERT INTO "User" ("id", "email", "role", "status", "updatedAt") VALUES ($1, $2, $3::"UserRole", $4::"AccountStatus", now())`

	exists, err := queries.AdminExists(ctx)
	require.NoError(t, err, "empty database: %v %v", exists, err)
	require.False(t, exists, "empty database: %v %v", exists, err)
	_, err = db.DB.Writer().Exec(ctx, insert, "u1", "tenant@example.com", "TENANT", "APPROVED")
	require.NoError(t, err)
	exists, _ = queries.AdminExists(ctx)
	assert.False(t, exists, "a tenant is not an admin")
	// An admin counts whatever the status of the account.
	_, err = db.DB.Writer().Exec(ctx, insert, "u2", "admin@example.com", "ADMIN", "REJECTED")
	require.NoError(t, err)
	exists, err = queries.AdminExists(ctx)
	assert.NoError(t, err, "rejected admin: %v %v", exists, err)
	assert.True(t, exists, "rejected admin: %v %v", exists, err)
}

func TestCountRows(t *testing.T) {
	db := dbtest.New(t)
	ctx := context.Background()
	counts := store.NewCounts(db.DB)
	_, err := db.DB.Writer().Exec(ctx, `INSERT INTO "User" ("id", "email", "role", "status", "updatedAt") VALUES ('u1', 'a@example.com', 'TENANT', 'APPROVED', now()), ('u2', 'b@example.com', 'TENANT', 'APPROVED', now())`)
	require.NoError(t, err)

	tables := []string{
		"homeownersAssociation", "apartment", "charge", "chargeNotification", "payment", "utilitySettlement",
		"meterReading", "annualCostSettlement", "user", "voting", "votingBallot", "votingConfirmation",
	}
	for _, table := range tables {
		want := int64(0)
		if table == "user" {
			want = 2
		}
		got, err := counts.CountRows(ctx, table)
		assert.NoError(t, err, "%s: %d %v", table, got, err)
		assert.Equal(t, want, got, "%s: %d %v", table, got, err)
	}
	_, err = counts.CountRows(ctx, "nope")
	assert.NotNil(t, err, "an unknown table is an error")
}

func TestCountVotingsByStatus(t *testing.T) {
	db := dbtest.New(t)
	ctx := context.Background()
	counts := store.NewCounts(db.DB)
	statements := []string{
		`INSERT INTO "HomeownersAssociation" ("id", "externalId", "name", "updatedAt") VALUES ('h1', 'X1', 'HOA', now())`,
		`INSERT INTO "Voting" ("id", "hoaId", "title", "status", "updatedAt") VALUES
			('v1', 'h1', 'A', 'DRAFT', now()), ('v2', 'h1', 'B', 'ACTIVE', now()), ('v3', 'h1', 'C', 'ACTIVE', now())`,
	}
	for _, statement := range statements {
		_, err := db.DB.Writer().Exec(ctx, statement)
		require.NoError(t, err)
	}

	got, err := counts.CountVotingsByStatus(ctx)
	require.NoError(t, err)
	want := map[string]int64{"DRAFT": 1, "ACTIVE": 2, "CLOSED": 0, "ARCHIVED": 0}
	require.Equal(t, len(want), len(got), "got %v", got)
	for status, count := range want {
		assert.Equal(t, count, got[status], "%s = %d", status, got[status])
	}
}
