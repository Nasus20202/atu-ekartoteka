package migrate_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

func TestStatusOnMigratedAndEmptyDatabases(t *testing.T) {
	ctx := context.Background()

	migrated := dbtest.New(t)
	report, err := migrate.Status(ctx, migrated.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Migrations) == 0 {
		t.Fatal("no migrations listed")
	}
	for _, migration := range report.Migrations {
		if !migration.Applied {
			t.Errorf("migration %s not applied on a migrated database", migration.Name)
		}
	}

	empty := dbtest.NewEmpty(t)
	pending, err := migrate.Status(ctx, empty.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending.Migrations) != len(report.Migrations) {
		t.Fatalf("pending list = %d, migrated list = %d", len(pending.Migrations), len(report.Migrations))
	}
	for _, migration := range pending.Migrations {
		if migration.Applied {
			t.Errorf("migration %s applied on an empty database", migration.Name)
		}
	}
}

func TestStatusWithCancelledContext(t *testing.T) {
	migrated := dbtest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := migrate.Status(ctx, migrated.URL); err == nil {
		t.Error("cancelled context must fail")
	}
	if _, err := migrate.Status(context.Background(), "postgresql://invalid:5432/nope"); err == nil {
		t.Error("unreachable database must fail")
	}
}

func TestStatusFSFailures(t *testing.T) {
	url := dbtest.New(t).URL
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := migrate.StatusFS(ctx, url, migrations.FS); err == nil {
		t.Error("cancelled status must fail")
	}
	if _, err := migrate.StatusFS(context.Background(), "postgresql://127.0.0.1:1/nope", migrations.FS); err == nil {
		t.Error("unreachable status must fail")
	}
}
