package migrate_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

var quiet = zap.NewNop()

func embedded(t *testing.T) []string {
	t.Helper()
	names, err := fs.Glob(migrations.FS, "*.sql")
	require.NoError(t, err, "embedded migrations: %v %v", names, err)
	require.NotEqual(t, 0, len(names), "embedded migrations: %v %v", names, err)
	for i, name := range names {
		names[i] = strings.TrimSuffix(name, ".sql")
	}
	return names
}

func scripts(files map[string]string) fstest.MapFS {
	fsys := fstest.MapFS{}
	for name, script := range files {
		fsys[name+".sql"] = &fstest.MapFile{Data: []byte("-- +goose Up\n" + script + "\n")}
	}
	return fsys
}

func scalar[T any](t *testing.T, target *dbtest.Database, sql string) T {
	t.Helper()
	var value T
	err := target.DB.Writer().QueryRow(context.Background(), sql).Scan(&value)
	require.NoError(t, err)
	return value
}

func TestRunAppliesEverythingOnce(t *testing.T) {
	target := dbtest.NewEmpty(t)
	ctx := context.Background()
	all := embedded(t)

	first, err := migrate.Run(ctx, target.URL, quiet)
	require.NoError(t, err)
	require.Equal(t, strings.Join(all, ","), strings.Join(first.Applied, ","), "first run: %+v", first)
	require.Equal(t, len(all), first.Total, "first run: %+v", first)
	second, err := migrate.Run(ctx, target.URL, quiet)
	require.NoError(t, err, "second run applied %v (%v)", second.Applied, err)
	require.Equal(t, 0, len(second.Applied), "second run applied %v (%v)", second.Applied, err)

	rows := scalar[int](t, target, `SELECT count(*) FROM goose_db_version WHERE is_applied AND version_id > 0`)
	assert.Equal(t, len(all), rows, "goose history rows = %d, want %d", rows, len(all))
}

func TestFailedMigrationRollsBackAndIsRetried(t *testing.T) {
	target := dbtest.NewEmpty(t)
	ctx := context.Background()
	broken := scripts(map[string]string{
		"0001_ok":     `CREATE TABLE "A" ("id" TEXT PRIMARY KEY);`,
		"0002_broken": `CREATE TABLE "B" ("id" TEXT PRIMARY KEY); SELECT * FROM "Missing";`,
		"0003_later":  `CREATE TABLE "C" ("id" TEXT PRIMARY KEY);`,
	})

	result, err := migrate.RunFS(ctx, target.URL, broken, quiet)
	var applyErr *migrate.ApplyError
	require.True(t, errors.As(err, &applyErr), "first run: %+v %v", result, err)
	require.Equal(t, "0002_broken", applyErr.Name, "first run: %+v %v", result, err)
	require.Equal(t, "0001_ok", strings.Join(result.Applied, ","), "first run: %+v %v", result, err)
	assert.True(t, strings.Contains(err.Error(), "Missing"), "the error names the cause: %v", err)
	assert.False(t, scalar[bool](t, target, `SELECT to_regclass('"B"') IS NOT NULL`), "the failed migration must roll back as a whole")

	fixed := scripts(map[string]string{
		"0001_ok":     `CREATE TABLE "A" ("id" TEXT PRIMARY KEY);`,
		"0002_broken": `CREATE TABLE "B" ("id" TEXT PRIMARY KEY);`,
		"0003_later":  `CREATE TABLE "C" ("id" TEXT PRIMARY KEY);`,
	})
	resolved, err := migrate.RunFS(ctx, target.URL, fixed, quiet)
	require.NoError(t, err, "after the fix: %v %v", resolved.Applied, err)
	require.Equal(t, "0002_broken,0003_later", strings.Join(resolved.Applied, ","), "after the fix: %v %v", resolved.Applied, err)
}

func TestRefusesASchemaWithoutHistory(t *testing.T) {
	target := dbtest.NewEmpty(t)
	_, err := target.DB.Writer().Exec(context.Background(), `CREATE TABLE "Existing" ("id" TEXT PRIMARY KEY)`)
	require.NoError(t, err)
	_, err = migrate.Run(context.Background(), target.URL, quiet)
	require.True(t, errors.Is(err, migrate.ErrSchemaNotEmpty), "got %v", err)
}

func TestConcurrentRunsApplyEachMigrationOnce(t *testing.T) {
	target := dbtest.NewEmpty(t)
	const runners = 4
	errs := make(chan error, runners)
	applied := make(chan int, runners)
	for range runners {
		go func() {
			result, err := migrate.Run(context.Background(), target.URL, quiet)
			applied <- len(result.Applied)
			errs <- err
		}()
	}
	total := 0
	for range runners {
		err := <-errs
		assert.NoError(t, err, "run: %v", err)
		total += <-applied
	}
	all := len(embedded(t))
	assert.Equal(t, all, total, "applied %d migrations in all, want %d", total, all)
}

func TestRunFSCancelledAndEmptyFS(t *testing.T) {
	migrated := dbtest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := migrate.RunFS(ctx, migrated.URL, migrations.FS, zap.NewNop())
	assert.NotNil(t, err, "cancelled RunFS must fail")
	_, err = migrate.RunFS(context.Background(), migrated.URL, fstest.MapFS{}, zap.NewNop())
	assert.NotNil(t, err, "an empty migration FS must fail")
}

func TestRunFSRefusesNonEmptySchemaAndBadMigration(t *testing.T) {
	ctx := context.Background()

	// Tables but no goose history: refuse without touching anything.
	empty := dbtest.NewEmpty(t)
	execOn(t, empty.URL, `CREATE TABLE stray (id int)`)
	_, err := migrate.RunFS(ctx, empty.URL, migrations.FS, quiet)
	require.True(t, errors.Is(err, migrate.ErrSchemaNotEmpty), "non-empty schema = %v, want ErrSchemaNotEmpty", err)

	// A migration whose SQL fails reports the failed migration.
	migrated := dbtest.NewEmpty(t)
	broken := fstest.MapFS{
		"20260101000000_broken.sql": &fstest.MapFile{Data: []byte("-- +goose Up\nSELECT this_is_not_sql;\n")},
	}
	_, err = migrate.RunFS(ctx, migrated.URL, broken, quiet)
	var applyErr *migrate.ApplyError
	require.True(t, errors.As(err, &applyErr), "broken migration = %v (%T), want ApplyError naming the migration", err, err)
	require.Equal(t, "20260101000000_broken", applyErr.Name, "broken migration = %v (%T), want ApplyError naming the migration", err, err)
}

func execOn(t *testing.T, url, sql string) {
	t.Helper()
	db, err := database.OpenSQL(url)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()
	_, err = db.ExecContext(context.Background(), sql)
	require.NoError(t, err)
}

func TestRunFSAcquireLockTimeout(t *testing.T) {
	// Hold the advisory lock on a side connection: the run's own acquire
	// times out on the short context instead of waiting the full window.
	migrated := dbtest.New(t)
	holder, err := database.Connect(context.Background(), migrated.URL)
	require.NoError(t, err)
	defer func() { _ = holder.Close(context.Background()) }()
	_, err = holder.Exec(context.Background(), `SELECT pg_advisory_lock($1)`, int64(72707369))
	require.NoError(t, err)
	defer func() { _, _ = holder.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, int64(72707369)) }()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	_, err = migrate.RunFS(ctx, migrated.URL, migrations.FS, quiet)
	require.True(t, errors.Is(err, migrate.ErrLockTimeout), "locked run = %v, want ErrLockTimeout", err)
}
