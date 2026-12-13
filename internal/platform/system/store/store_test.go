package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/system/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestAdminExists(t *testing.T) {
	db := dbtest.Shared(t)
	ctx := context.Background()
	queries := store.NewReads(db.DB)
	insert := `INSERT INTO "User" ("id", "email", "role", "status", "updatedAt") VALUES ($1, $2, $3::"UserRole", $4::"AccountStatus", now())`

	if exists, err := queries.AdminExists(ctx); err != nil || exists {
		t.Fatalf("empty database: %v %v", exists, err)
	}
	if _, err := db.DB.Writer().Exec(ctx, insert, "u1", "tenant@example.com", "TENANT", "APPROVED"); err != nil {
		t.Fatal(err)
	}
	if exists, _ := queries.AdminExists(ctx); exists {
		t.Error("a tenant is not an admin")
	}
	// An admin counts whatever the status of the account.
	if _, err := db.DB.Writer().Exec(ctx, insert, "u2", "admin@example.com", "ADMIN", "REJECTED"); err != nil {
		t.Fatal(err)
	}
	if exists, err := queries.AdminExists(ctx); err != nil || !exists {
		t.Errorf("rejected admin: %v %v", exists, err)
	}
}

func TestCountRows(t *testing.T) {
	db := dbtest.New(t)
	ctx := context.Background()
	counts := store.NewCounts(db.DB)
	if _, err := db.DB.Writer().Exec(ctx, `INSERT INTO "User" ("id", "email", "role", "status", "updatedAt") VALUES ('u1', 'a@example.com', 'TENANT', 'APPROVED', now()), ('u2', 'b@example.com', 'TENANT', 'APPROVED', now())`); err != nil {
		t.Fatal(err)
	}

	tables := []string{
		"homeownersAssociation", "apartment", "charge", "chargeNotification", "payment", "utilitySettlement",
		"meterReading", "annualCostSettlement", "user", "voting", "votingBallot", "votingConfirmation",
	}
	for _, table := range tables {
		want := int64(0)
		if table == "user" {
			want = 2
		}
		if got, err := counts.CountRows(ctx, table); err != nil || got != want {
			t.Errorf("%s: %d %v", table, got, err)
		}
	}
	if _, err := counts.CountRows(ctx, "nope"); err == nil {
		t.Error("an unknown table is an error")
	}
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
		if _, err := db.DB.Writer().Exec(ctx, statement); err != nil {
			t.Fatal(err)
		}
	}

	got, err := counts.CountVotingsByStatus(ctx)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int64{"DRAFT": 1, "ACTIVE": 2, "CLOSED": 0, "ARCHIVED": 0}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for status, count := range want {
		if got[status] != count {
			t.Errorf("%s = %d", status, got[status])
		}
	}
}
