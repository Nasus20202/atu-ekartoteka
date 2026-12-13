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

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

var quiet = zap.NewNop()

func embedded(t *testing.T) []string {
	t.Helper()
	names, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil || len(names) == 0 {
		t.Fatalf("embedded migrations: %v %v", names, err)
	}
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
	if err := target.DB.Writer().QueryRow(context.Background(), sql).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestRunAppliesEverythingOnce(t *testing.T) {
	target := dbtest.NewEmpty(t)
	ctx := context.Background()
	all := embedded(t)

	first, err := migrate.Run(ctx, target.URL, quiet)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(first.Applied, ",") != strings.Join(all, ",") || first.Total != len(all) {
		t.Fatalf("first run: %+v", first)
	}
	second, err := migrate.Run(ctx, target.URL, quiet)
	if err != nil || len(second.Applied) != 0 {
		t.Fatalf("second run applied %v (%v)", second.Applied, err)
	}

	if rows := scalar[int](t, target, `SELECT count(*) FROM goose_db_version WHERE is_applied AND version_id > 0`); rows != len(all) {
		t.Errorf("goose history rows = %d, want %d", rows, len(all))
	}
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
	if !errors.As(err, &applyErr) || applyErr.Name != "0002_broken" || strings.Join(result.Applied, ",") != "0001_ok" {
		t.Fatalf("first run: %+v %v", result, err)
	}
	if !strings.Contains(err.Error(), "Missing") {
		t.Errorf("the error names the cause: %v", err)
	}
	if scalar[bool](t, target, `SELECT to_regclass('"B"') IS NOT NULL`) {
		t.Error("the failed migration must roll back as a whole")
	}

	fixed := scripts(map[string]string{
		"0001_ok":     `CREATE TABLE "A" ("id" TEXT PRIMARY KEY);`,
		"0002_broken": `CREATE TABLE "B" ("id" TEXT PRIMARY KEY);`,
		"0003_later":  `CREATE TABLE "C" ("id" TEXT PRIMARY KEY);`,
	})
	resolved, err := migrate.RunFS(ctx, target.URL, fixed, quiet)
	if err != nil || strings.Join(resolved.Applied, ",") != "0002_broken,0003_later" {
		t.Fatalf("after the fix: %v %v", resolved.Applied, err)
	}
}

func TestRefusesASchemaWithoutHistory(t *testing.T) {
	target := dbtest.NewEmpty(t)
	if _, err := target.DB.Writer().Exec(context.Background(), `CREATE TABLE "Existing" ("id" TEXT PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	if _, err := migrate.Run(context.Background(), target.URL, quiet); !errors.Is(err, migrate.ErrSchemaNotEmpty) {
		t.Fatalf("got %v", err)
	}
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
		if err := <-errs; err != nil {
			t.Errorf("run: %v", err)
		}
		total += <-applied
	}
	if all := len(embedded(t)); total != all {
		t.Errorf("applied %d migrations in all, want %d", total, all)
	}
}

func TestRunFSCancelledAndEmptyFS(t *testing.T) {
	migrated := dbtest.New(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := migrate.RunFS(ctx, migrated.URL, migrations.FS, zap.NewNop()); err == nil {
		t.Error("cancelled RunFS must fail")
	}
	if _, err := migrate.RunFS(context.Background(), migrated.URL, fstest.MapFS{}, zap.NewNop()); err == nil {
		t.Error("an empty migration FS must fail")
	}
}

func TestRunFSRefusesNonEmptySchemaAndBadMigration(t *testing.T) {
	ctx := context.Background()

	// Tables but no goose history: refuse without touching anything.
	empty := dbtest.NewEmpty(t)
	execOn(t, empty.URL, `CREATE TABLE stray (id int)`)
	if _, err := migrate.RunFS(ctx, empty.URL, migrations.FS, quiet); !errors.Is(err, migrate.ErrSchemaNotEmpty) {
		t.Fatalf("non-empty schema = %v, want ErrSchemaNotEmpty", err)
	}

	// A migration whose SQL fails reports the failed migration.
	migrated := dbtest.NewEmpty(t)
	broken := fstest.MapFS{
		"20260101000000_broken.sql": &fstest.MapFile{Data: []byte("-- +goose Up\nSELECT this_is_not_sql;\n")},
	}
	_, err := migrate.RunFS(ctx, migrated.URL, broken, quiet)
	var applyErr *migrate.ApplyError
	if !errors.As(err, &applyErr) || applyErr.Name != "20260101000000_broken" {
		t.Fatalf("broken migration = %v (%T), want ApplyError naming the migration", err, err)
	}
}

func execOn(t *testing.T, url, sql string) {
	t.Helper()
	db, err := database.OpenSQL(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	if _, err := db.ExecContext(context.Background(), sql); err != nil {
		t.Fatal(err)
	}
}

func TestRunFSAcquireLockTimeout(t *testing.T) {
	// Hold the advisory lock on a side connection: the run's own acquire
	// times out on the short context instead of waiting the full window.
	migrated := dbtest.New(t)
	holder, err := database.Connect(context.Background(), migrated.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = holder.Close(context.Background()) }()
	if _, err := holder.Exec(context.Background(), `SELECT pg_advisory_lock($1)`, int64(72707369)); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = holder.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, int64(72707369)) }()

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := migrate.RunFS(ctx, migrated.URL, migrations.FS, quiet); !errors.Is(err, migrate.ErrLockTimeout) {
		t.Fatalf("locked run = %v, want ErrLockTimeout", err)
	}
}
