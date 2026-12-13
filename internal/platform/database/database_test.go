package database_test

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func TestURLParametersReachTheServer(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{
		URL:      shared.URL + "?search_path=public",
		MaxConns: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var searchPath string
	if err := db.Writer().QueryRow(ctx, `SHOW search_path`).Scan(&searchPath); err != nil || searchPath != "public" {
		t.Errorf("search_path = %q (%v)", searchPath, err)
	}
	if health := db.Check(ctx); !health.OK() || len(health) != 1 || health[0].Pool != "writer" {
		t.Errorf("health check on a migrated database: %+v", health)
	}
}

func TestOpenRejectsBadConfigurationWithoutLeakingTheURL(t *testing.T) {
	if _, err := database.Open(context.Background(), database.Config{}); err == nil {
		t.Error("an empty URL must be refused")
	}
	_, err := database.Open(context.Background(), database.Config{URL: "postgresql://user:s3cret@host:notaport/db"})
	if err == nil || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("error must not quote the password: %v", err)
	}
}

const unreachableURL = "postgresql://postgres:postgres@127.0.0.1:1/none?connect_timeout=1"

func TestHealthCheckFailsWhenTheDatabaseIsUnreachable(t *testing.T) {
	db, err := database.Open(context.Background(), database.Config{URL: unreachableURL, ConnectionTimeoutMS: 500})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if db.Check(context.Background()).OK() {
		t.Error("an unreachable database must not be healthy")
	}
}

// The old check was a read, which the replica extension sent to a replica: a
// healthy replica hid a primary that was down.
func TestHealthCheckSeesADeadWriterBehindAHealthyReader(t *testing.T) {
	shared := dbtest.Shared(t)
	db, err := database.Open(context.Background(), database.Config{
		URL: unreachableURL, ReplicaURLs: []string{shared.URL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	health := db.Check(context.Background())
	failed := health.Failed()
	if health.OK() || len(health) != 2 || len(failed) != 1 || failed[0].Pool != "writer" || health[1].Pool != "reader-0" || health[1].Err != nil {
		t.Errorf("health: %+v", health)
	}
}

func TestHealthCheckSeesADeadReader(t *testing.T) {
	shared := dbtest.Shared(t)
	db, err := database.Open(context.Background(), database.Config{
		URL: shared.URL, ReplicaURLs: []string{shared.URL, unreachableURL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	health := db.Check(context.Background())
	failed := health.Failed()
	if len(failed) != 1 || failed[0].Pool != "reader-1" {
		t.Errorf("failed pools: %+v", failed)
	}
	if !health.OK() || !health.Degraded() {
		t.Errorf("a dead reader must degrade, not fail: %+v", health)
	}
}

func TestReadersRotateAndFallBackToTheWriter(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()

	single := shared.DB
	if single.Reader(ctx) != single.Writer() {
		t.Error("without replicas the reader is the writer")
	}

	db, err := database.Open(ctx, database.Config{URL: shared.URL, ReplicaURLs: []string{shared.URL, shared.URL}, MaxConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	first, second, third := db.Reader(ctx), db.Reader(ctx), db.Reader(ctx)
	if first == second || first != third || first == db.Writer() {
		t.Error("readers must rotate round robin and differ from the writer")
	}
	if db.Reader(database.WithStickyWriter(ctx)) != db.Writer() {
		t.Error("a sticky context must read from the writer")
	}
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
	if err != nil || count("tx-commit") != 1 {
		t.Errorf("commit: %v", err)
	}

	boom := errors.New("boom")
	err = db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		_, _ = tx.Exec(ctx, insert, "tx-rollback")
		return boom
	})
	if !errors.Is(err, boom) || count("tx-rollback") != 0 {
		t.Errorf("rollback on error: %v", err)
	}

	func() {
		defer func() { _ = recover() }()
		_ = db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
			_, _ = tx.Exec(ctx, insert, "tx-panic")
			panic("stop")
		})
	}()
	if count("tx-panic") != 0 {
		t.Error("a panic must roll back")
	}
}

func TestTimestampsAreStoredInUTC(t *testing.T) {
	db := dbtest.Shared(t).DB
	ctx := context.Background()
	warsaw := time.FixedZone("CET", 3600)
	local := time.Date(2026, 11, 5, 11, 0, 0, 0, warsaw) // 10:00 UTC

	if _, err := db.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key", "claimedAt") VALUES ('utc', $1)`, local); err != nil {
		t.Fatal(err)
	}
	var text string
	var back time.Time
	err := db.Writer().QueryRow(ctx, `SELECT "claimedAt"::text, "claimedAt" FROM "CronRun" WHERE "key" = 'utc'`).Scan(&text, &back)
	if err != nil || text != "2026-11-05 10:00:00" || !back.Equal(local) {
		t.Errorf("stored %q, read %v (%v)", text, back, err)
	}
}

func TestAcquireTimeoutFailsFast(t *testing.T) {
	shared := dbtest.Shared(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{URL: shared.URL, MaxConns: 1, ConnectionTimeoutMS: 200})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	started := time.Now()
	err = db.InTx(ctx, func(ctx context.Context, _ database.Querier) error {
		_, inner := db.Writer().Exec(ctx, `SELECT 1`)
		return inner
	})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(started) > 5*time.Second {
		t.Errorf("a busy pool must fail after the connection timeout: %v after %v", err, time.Since(started))
	}
}

func databaseName(ctx context.Context, t *testing.T, db *database.DB) string {
	t.Helper()
	var name string
	if err := db.Reader(ctx).QueryRow(ctx, `SELECT current_database()`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	return name
}

// The reader is a different migrated database, so the answering pool is
// visible in current_database().
func TestReaderHitsReplicaAndStickyWriterHitsWriter(t *testing.T) {
	writer := dbtest.NewEmpty(t)
	replica := dbtest.NewEmpty(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{URL: writer.URL, ReplicaURLs: []string{replica.URL}, MaxConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if got := databaseName(ctx, t, db); got != replicaName(t, replica.URL) {
		t.Errorf("plain read answered by %q, want the replica database", got)
	}
	if got := databaseName(database.WithStickyWriter(ctx), t, db); got != replicaName(t, writer.URL) {
		t.Errorf("sticky read answered by %q, want the writer database", got)
	}
}

func replicaName(t *testing.T, rawURL string) string {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(parsed.Path, "/")
}

func TestReaderFallsBackToWriterWhenReplicaIsUnreachable(t *testing.T) {
	writer := dbtest.Shared(t)
	ctx := context.Background()
	db, err := database.Open(ctx, database.Config{
		URL: writer.URL, ReplicaURLs: []string{unreachableURL}, MaxConns: 2, ConnectionTimeoutMS: 500,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if got := databaseName(ctx, t, db); got != replicaName(t, writer.URL) {
		t.Errorf("fallback read answered by %q, want the writer database", got)
	}
}
