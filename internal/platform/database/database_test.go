package database_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestURLParametersReachTheServer(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()
	withSearchPath, err := url.Parse(shared.URL)
	require.NoError(t, err)
	query := withSearchPath.Query()
	query.Set("search_path", "public")
	withSearchPath.RawQuery = query.Encode()
	db, err := database.Open(ctx, database.Config{
		URL:      withSearchPath.String(),
		MaxConns: 2,
	})
	require.NoError(t, err)
	defer db.Close()

	var searchPath string
	err = db.Writer().QueryRow(ctx, `SHOW search_path`).Scan(&searchPath)
	require.NoError(t, err, "search_path = %q (%v)", searchPath, err)
	assert.Equal(t, "public", searchPath, "search_path = %q (%v)", searchPath, err)
	health := db.Check(ctx)
	assert.True(t, health.OK(), "health check on a migrated database: %+v", health)
	assert.Len(t, health, 1, "health check on a migrated database: %+v", health)
	assert.Equal(t, "writer", health[0].Pool, "health check on a migrated database: %+v", health)
}

func TestOpenRejectsBadConfigurationWithoutLeakingTheURL(t *testing.T) {
	_, err := database.Open(context.Background(), database.Config{})
	require.Error(t, err, "an empty URL must be refused")
	_, err = database.Open(context.Background(), database.Config{URL: "postgresql://user:s3cret@host:notaport/db"})
	require.Error(t, err, "error must not quote the password: %v", err)
	assert.NotContains(t, err.Error(), "s3cret", "error must not quote the password: %v", err)
}

const unreachableURL = "postgresql://postgres:postgres@127.0.0.1:1/none?connect_timeout=1"

func TestHealthCheckFailsWhenTheDatabaseIsUnreachable(t *testing.T) {
	db, err := database.Open(context.Background(), database.Config{URL: unreachableURL, ConnectionTimeoutMS: 500})
	require.NoError(t, err)
	defer db.Close()
	assert.False(t, db.Check(context.Background()).OK(), "an unreachable database must not be healthy")
}

// The old check was a read, which the replica extension sent to a replica: a
// healthy replica hid a primary that was down.
func TestHealthCheckSeesADeadWriterBehindAHealthyReader(t *testing.T) {
	shared := dbtest.Shared(t)
	db, err := database.Open(context.Background(), database.Config{
		URL: unreachableURL, ReplicaURLs: []string{shared.URL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	require.NoError(t, err)
	defer db.Close()

	health := db.Check(context.Background())
	failed := health.Failed()
	assert.False(t, health.OK(), "health: %+v", health)
	assert.Len(t, health, 2, "health: %+v", health)
	assert.Len(t, failed, 1, "health: %+v", health)
	assert.Equal(t, "writer", failed[0].Pool, "health: %+v", health)
	assert.Equal(t, "reader-0", health[1].Pool, "health: %+v", health)
	require.NoError(t, health[1].Err, "health: %+v", health)
}

func TestHealthCheckSeesADeadReader(t *testing.T) {
	shared := dbtest.Shared(t)
	db, err := database.Open(context.Background(), database.Config{
		URL: shared.URL, ReplicaURLs: []string{shared.URL, unreachableURL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	require.NoError(t, err)
	defer db.Close()

	health := db.Check(context.Background())
	failed := health.Failed()
	assert.Len(t, failed, 1, "failed pools: %+v", failed)
	assert.Equal(t, "reader-1", failed[0].Pool, "failed pools: %+v", failed)
	assert.True(t, health.OK(), "a dead reader must degrade, not fail: %+v", health)
	assert.True(t, health.Degraded(), "a dead reader must degrade, not fail: %+v", health)
}

func TestReadersRotateAndFallBackToTheWriter(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()

	single := shared.DB
	assert.Equal(t, single.Writer(), single.Reader(ctx), "without replicas the reader is the writer")

	db, err := database.Open(ctx, database.Config{URL: shared.URL, ReplicaURLs: []string{shared.URL, shared.URL}, MaxConns: 2})
	require.NoError(t, err)
	defer db.Close()
	first, second, third := db.Reader(ctx), db.Reader(ctx), db.Reader(ctx)
	assert.NotEqual(t, second, first, "readers must rotate round robin and differ from the writer")
	assert.Equal(t, third, first, "readers must rotate round robin and differ from the writer")
	assert.NotEqual(t, db.Writer(), first, "readers must rotate round robin and differ from the writer")
	assert.Equal(t, db.Writer(), db.Reader(database.WithStickyWriter(ctx)), "a sticky context must read from the writer")
}

func TestInTxCommitsAndRollsBack(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	insert := `INSERT INTO "CronRun" ("key") VALUES ($1)`
	count := func(key string) (n int) {
		_ = db.Writer().QueryRow(ctx, `SELECT count(*) FROM "CronRun" WHERE "key" = $1`, key).Scan(&n)
		return n
	}

	err := db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		if _, err := tx.Exec(ctx, insert, "tx-commit"); err != nil {
			return err
		}
		var seen int
		return tx.QueryRow(ctx, `SELECT count(*) FROM "CronRun" WHERE "key" = 'tx-commit'`).Scan(&seen)
	})
	require.NoError(t, err, "commit: %v", err)
	assert.Equal(t, 1, count("tx-commit"), "commit: %v", err)

	boom := errors.New("boom")
	err = db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		_, _ = tx.Exec(ctx, insert, "tx-rollback")
		return boom
	})
	require.ErrorIs(t, err, boom, "rollback on error: %v", err)
	assert.Equal(t, 0, count("tx-rollback"), "rollback on error: %v", err)

	func() {
		defer func() { _ = recover() }()
		_ = db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
			_, _ = tx.Exec(ctx, insert, "tx-panic")
			panic("stop")
		})
	}()
	assert.Equal(t, 0, count("tx-panic"), "a panic must roll back")
}

func TestTimestampsAreStoredInUTC(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	warsaw := time.FixedZone("CET", 3600)
	local := time.Date(2026, 11, 5, 11, 0, 0, 0, warsaw) // 10:00 UTC

	_, err := db.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key", "claimedAt") VALUES ('utc', $1)`, local)
	require.NoError(t, err)
	var text string
	var back time.Time
	err = db.Writer().QueryRow(ctx, `SELECT "claimedAt"::text, "claimedAt" FROM "CronRun" WHERE "key" = 'utc'`).Scan(&text, &back)
	require.NoError(t, err, "stored %q, read %v (%v)", text, back, err)
	assert.Equal(t, "2026-11-05 10:00:00", text, "stored %q, read %v (%v)", text, back, err)
	assert.True(t, back.Equal(local), "stored %q, read %v (%v)", text, back, err)
}

func TestAcquireTimeoutFailsFast(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{URL: shared.URL, MaxConns: 1, ConnectionTimeoutMS: 200})
	require.NoError(t, err)
	defer db.Close()

	started := time.Now()
	err = db.InTx(ctx, func(ctx context.Context, _ database.Querier) error {
		_, inner := db.Writer().Exec(ctx, `SELECT 1`)
		return inner
	})
	require.ErrorIs(t, err, context.DeadlineExceeded, "a busy pool must fail after the connection timeout: %v after %v", err, time.Since(started))
	assert.LessOrEqual(t, time.Since(started), 5*time.Second, "a busy pool must fail after the connection timeout: %v after %v", err, time.Since(started))
}

func databaseName(ctx context.Context, t *testing.T, db *database.DB) string {
	t.Helper()
	var name string
	err := db.Reader(ctx).QueryRow(ctx, `SELECT current_database()`).Scan(&name)
	require.NoError(t, err)
	return name
}

// The reader is a different migrated database, so the answering pool is
// visible in current_database().
func TestReaderHitsReplicaAndStickyWriterHitsWriter(t *testing.T) {
	writer := dbtest.NewEmpty(t)
	replica := dbtest.NewEmpty(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{URL: writer.URL, ReplicaURLs: []string{replica.URL}, MaxConns: 2})
	require.NoError(t, err)
	defer db.Close()

	got := databaseName(ctx, t, db)
	assert.Equal(t, replicaName(t, replica.URL), got, "plain read answered by %q, want the replica database", got)
	got = databaseName(database.WithStickyWriter(ctx), t, db)
	assert.Equal(t, replicaName(t, writer.URL), got, "sticky read answered by %q, want the writer database", got)
}

func replicaName(t *testing.T, rawURL string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	require.NoError(t, err)
	return strings.TrimPrefix(parsed.Path, "/")
}

func TestReaderFallsBackToWriterWhenReplicaIsUnreachable(t *testing.T) {
	writer := dbtest.Shared(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{
		URL: writer.URL, ReplicaURLs: []string{unreachableURL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	require.NoError(t, err)
	defer db.Close()

	got := databaseName(ctx, t, db)
	assert.Equal(t, replicaName(t, writer.URL), got, "fallback read answered by %q, want the writer database", got)
}
