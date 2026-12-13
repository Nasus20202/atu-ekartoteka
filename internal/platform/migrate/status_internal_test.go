package migrate_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

func TestStatusOnMigratedAndEmptyDatabases(t *testing.T) {
	ctx := context.Background()

	migrated := dbtest.New(t)
	report, err := migrate.Status(ctx, migrated.URL)
	require.NoError(t, err)
	require.NotEqual(t, 0, len(report.Migrations), "no migrations listed")
	for _, migration := range report.Migrations {
		assert.True(t, migration.Applied, "migration %s not applied on a migrated database", migration.Name)
	}

	empty := dbtest.NewEmpty(t)
	pending, err := migrate.Status(ctx, empty.URL)
	require.NoError(t, err)
	require.Equal(t, len(report.Migrations), len(pending.Migrations), "pending list = %d, migrated list = %d", len(pending.Migrations), len(report.Migrations))
	for _, migration := range pending.Migrations {
		assert.False(t, migration.Applied, "migration %s applied on an empty database", migration.Name)
	}
}

func TestStatusWithCancelledContext(t *testing.T) {
	migrated := dbtest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := migrate.Status(ctx, migrated.URL)
	assert.NotNil(t, err, "cancelled context must fail")
	_, err = migrate.Status(context.Background(), "postgresql://invalid:5432/nope")
	assert.NotNil(t, err, "unreachable database must fail")
}

func TestStatusFSFailures(t *testing.T) {
	url := dbtest.New(t).URL
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := migrate.StatusFS(ctx, url, migrations.FS)
	assert.NotNil(t, err, "cancelled status must fail")
	_, err = migrate.StatusFS(context.Background(), "postgresql://127.0.0.1:1/nope", migrations.FS)
	assert.NotNil(t, err, "unreachable status must fail")
}
