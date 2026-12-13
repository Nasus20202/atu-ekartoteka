// Package migrate applies the goose SQL migrations embedded in the binary.
package migrate

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/migrations"
)

// Errors that stop a run before anything is applied.
var (
	// ErrSchemaNotEmpty refuses a database that has tables but no migration
	// history: it was not created by migrations.
	ErrSchemaNotEmpty = errors.New("the database schema is not empty and has no migration history; reset the database before migrating")
	// ErrLockTimeout is returned when another run holds the migration lock.
	ErrLockTimeout = errors.New("timed out waiting for the migration advisory lock")
)

// ApplyError reports the migration whose script failed. Its transaction was
// rolled back, so the next run tries it again.
type ApplyError struct {
	Name string
	Err  error
}

func (e *ApplyError) Error() string {
	return fmt.Sprintf("migration %s failed to apply: %v", e.Name, e.Err)
}

func (e *ApplyError) Unwrap() error { return e.Err }

// Result lists what a run did.
type Result struct {
	Applied []string
	Total   int
}

// history query: whether goose has a version table, and whether the schema
// holds no table at all.
const historyQuery = `SELECT
    to_regclass('goose_db_version') IS NOT NULL,
    NOT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema())`

// refuseNonEmptySchema refuses a database that has tables but no goose
// history: it was not created by these migrations (a reset staging database
// is empty when migrate runs).
func refuseNonEmptySchema(ctx context.Context, db *sql.DB) error {
	var goose, empty bool
	if err := db.QueryRowContext(ctx, historyQuery).Scan(&goose, &empty); err != nil {
		return err
	}
	if !goose && !empty {
		return ErrSchemaNotEmpty
	}
	return nil
}

// The advisory lock around a migrate run, so concurrent runs apply each
// migration once.
const (
	advisoryLockID      = 72707369
	advisoryLockTimeout = 10 * time.Second
	// gooseLockRetry is how often and how many times goose asks for its own lock.
	gooseLockRetryPeriod = 1
	gooseLockRetries     = 30
)

// Run applies every embedded migration the database has not recorded.
func Run(ctx context.Context, databaseURL string, logger *zap.Logger) (Result, error) {
	return RunFS(ctx, databaseURL, migrations.FS, logger)
}

// RunFS applies the migrations of fsys (`<version>_<name>.sql` files).
func RunFS(ctx context.Context, databaseURL string, fsys fs.FS, logger *zap.Logger) (Result, error) {
	conn, err := database.Connect(ctx, databaseURL)
	if err != nil {
		return Result{}, fmt.Errorf("connect to the database: %w", err)
	}
	defer func() { _ = conn.Close(context.WithoutCancel(ctx)) }()
	if err := acquire(ctx, conn); err != nil {
		return Result{}, err
	}
	defer release(conn)

	db, err := database.OpenSQL(databaseURL)
	if err != nil {
		return Result{}, err
	}
	defer func() { _ = db.Close() }()

	provider, err := newProvider(db, fsys)
	if err != nil {
		return Result{}, err
	}
	result := Result{Applied: []string{}, Total: len(provider.ListSources())}

	if err := refuseNonEmptySchema(ctx, db); err != nil {
		return result, err
	}

	applied, err := provider.Up(ctx)
	var partial *goose.PartialError
	if errors.As(err, &partial) {
		applied = partial.Applied
		err = &ApplyError{Name: nameOf(partial.Failed.Source), Err: partial.Err}
	}
	for _, migration := range applied {
		result.Applied = append(result.Applied, nameOf(migration.Source))
		logger.Info("Applied migration", zap.Any("migration", nameOf(migration.Source)), zap.Int64("durationMs", migration.Duration.Milliseconds()))
	}
	return result, err
}

func newProvider(db *sql.DB, fsys fs.FS) (*goose.Provider, error) {
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(gooseLockRetryPeriod, gooseLockRetries))
	if err != nil {
		return nil, err
	}
	return goose.NewProvider(goose.DialectPostgres, db, fsys,
		goose.WithSessionLocker(locker),
		goose.WithDisableGlobalRegistry(true),
	)
}

// nameOf is the file name without `.sql`: `20251117233430_init`.
func nameOf(source *goose.Source) string {
	return strings.TrimSuffix(path.Base(source.Path), path.Ext(source.Path))
}

func acquire(ctx context.Context, conn *database.Conn) error {
	lockCtx, cancel := context.WithTimeout(ctx, advisoryLockTimeout)
	defer cancel()
	if _, err := conn.Exec(lockCtx, `SELECT pg_advisory_lock($1)`, int64(advisoryLockID)); err != nil {
		return fmt.Errorf("%w: %w", ErrLockTimeout, err)
	}
	return nil
}

func release(conn *database.Conn) {
	ctx, cancel := context.WithTimeout(context.Background(), advisoryLockTimeout)
	defer cancel()
	_, _ = conn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, int64(advisoryLockID))
}
