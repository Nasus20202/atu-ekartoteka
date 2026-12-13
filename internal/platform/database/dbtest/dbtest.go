// Package dbtest gives a test a freshly migrated database of its own.
package dbtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
)

const (
	urlEnv       = "TEST_DATABASE_URL"
	defaultURL   = "postgresql://postgres:postgres@localhost:55432/postgres" //nolint:gosec // G101: the local test server, documented in CONTRACTS.md
	namePrefix   = "gotest_"
	setupTimeout = 2 * time.Minute
	createTries  = 5
	testMaxConns = 5
)

// Database is a throwaway database and how to reach it.
type Database struct {
	DB  *database.DB
	URL string
}

var (
	sharedOnce sync.Once
	shared     *Database
	errShared  error
)

// Shared returns one migrated database for the whole test binary (one per
// package). It is dropped by Main, which the package's TestMain must call.
func Shared(t testing.TB) *Database {
	t.Helper()
	sharedOnce.Do(func() { shared, errShared = create(true) })
	require.NoError(t, errShared, "dbtest: %v", errShared)
	return shared
}

// Main runs the tests of a package and drops its shared database afterwards.
func Main(m *testing.M) {
	code := m.Run()
	if shared != nil {
		shared.drop()
	}
	os.Exit(code)
}

// New returns a database only this test uses, migrated; it is dropped when
// the test ends.
func New(t testing.TB) *Database {
	t.Helper()
	created, err := create(true)
	require.NoError(t, err, "dbtest: %v", err)
	t.Cleanup(created.drop)
	return created
}

// NewEmpty returns a database without any tables, for migration tests.
func NewEmpty(t testing.TB) *Database {
	t.Helper()
	created, err := create(false)
	require.NoError(t, err, "dbtest: %v", err)
	t.Cleanup(created.drop)
	return created
}

// Open opens another set of pools on the same database, as another replica of
// the application would. It is closed when the test ends.
func (d *Database) Open(t testing.TB) *database.DB {
	t.Helper()
	db, err := database.Open(context.Background(), database.Config{URL: d.URL, MaxConns: testMaxConns})
	require.NoError(t, err, "dbtest: open: %v", err)
	t.Cleanup(db.Close)
	return db
}

func create(migrated bool) (*Database, error) {
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()

	adminURL := AdminURL()
	name := uniqueName()
	if err := adminExec(ctx, adminURL, fmt.Sprintf(`CREATE DATABASE %q TEMPLATE template0`, name)); err != nil {
		return nil, fmt.Errorf("create database: %w", err)
	}
	created := &Database{URL: withDatabase(adminURL, name)}

	if migrated {
		logger := zap.NewNop()
		if _, err := migrate.Run(ctx, created.URL, logger); err != nil {
			created.drop()
			return nil, fmt.Errorf("migrate: %w", err)
		}
	}

	db, err := database.Open(ctx, database.Config{URL: created.URL, MaxConns: testMaxConns})
	if err != nil {
		created.drop()
		return nil, err
	}
	created.DB = db
	return created, nil
}

func (d *Database) drop() {
	if d.DB != nil {
		d.DB.Close()
	}
	ctx, cancel := context.WithTimeout(context.Background(), setupTimeout)
	defer cancel()
	parsed, _ := url.Parse(d.URL)
	name := strings.TrimPrefix(parsed.Path, "/")
	_ = adminExec(ctx, AdminURL(), fmt.Sprintf(`DROP DATABASE IF EXISTS %q WITH (FORCE)`, name))
}

// AdminURL is the server the throwaway databases are created on.
func AdminURL() string {
	if value := os.Getenv(urlEnv); value != "" {
		return value
	}
	return defaultURL
}

// adminExec retries: concurrent CREATE DATABASE statements of parallel test
// packages can collide on the template.
func adminExec(ctx context.Context, adminURL, statement string) error {
	var lastErr error
	for attempt := range createTries {
		conn, err := database.Connect(ctx, adminURL)
		if err == nil {
			_, err = conn.Exec(ctx, statement)
			_ = conn.Close(ctx)
			if err == nil {
				return nil
			}
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 200 * time.Millisecond):
		}
	}
	return lastErr
}

func uniqueName() string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		panic(err)
	}
	return fmt.Sprintf("%s%d_%s", namePrefix, os.Getpid(), hex.EncodeToString(raw[:]))
}

func withDatabase(rawURL, name string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		panic(err)
	}
	parsed.Path = "/" + name
	return parsed.String()
}
