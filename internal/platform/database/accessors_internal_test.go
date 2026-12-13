package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func openTestDB(t *testing.T, opts ...Option) (*DB, string) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{URL: url}, opts...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	return db, url
}

func TestWithQueryTracerAndPoolAccessors(t *testing.T) {
	names := []string{}
	db, _ := openTestDB(t, WithQueryTracer(func(name string) pgx.QueryTracer {
		names = append(names, name)
		return nil
	}))
	if len(names) == 0 || names[0] != writerPoolName {
		t.Fatalf("tracer pool names = %v", names)
	}
	if db.WriterPool() == nil {
		t.Error("WriterPool must expose the primary pool")
	}
	if pools := db.Pools(); len(pools) != 1 || pools[0] != db.WriterPool() {
		t.Errorf("pools = %v", pools)
	}
	// The writer answers through the traced pool.
	var one int
	if err := db.Writer().QueryRow(context.Background(), "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Errorf("row = %d %v", one, err)
	}
}

func TestTracerForWithoutTracer(t *testing.T) {
	var settings options
	if settings.tracerFor("writer") != nil {
		t.Error("no tracer configured must yield nil")
	}
	settings.tracer = func(string) pgx.QueryTracer { return nil }
	if settings.tracerFor("writer") != nil {
		t.Error("a nil-returning tracer must yield nil")
	}
}

func TestInTxSerializableWithTimeout(t *testing.T) {
	db, _ := openTestDB(t)
	committed := false
	err := db.InTx(context.Background(), func(ctx context.Context, tx Querier) error {
		committed = true
		_, execErr := tx.Exec(ctx, "SELECT 1")
		return execErr
	}, Serializable(), WithTimeout(5*time.Second))
	if err != nil || !committed {
		t.Fatalf("serializable tx = %v committed=%v", err, committed)
	}
	boom := errors.New("boom")
	if err := db.InTx(context.Background(), func(context.Context, Querier) error { return boom }); !errors.Is(err, boom) {
		t.Errorf("rollback err = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := db.InTx(ctx, func(context.Context, Querier) error { return nil }); err == nil {
		t.Error("cancelled transaction must fail")
	}
}

func TestPoolCopyFromAndBatch(t *testing.T) {
	db, _ := openTestDB(t)
	ctx := context.Background()
	if _, err := db.Writer().Exec(ctx, `CREATE TEMP TABLE IF NOT EXISTS copy_probe (n int)`); err != nil {
		t.Fatal(err)
	}
	rows := pgx.CopyFromRows([][]any{{1}, {2}})
	// TEMP tables live on one connection; the pool may switch, so use a real
	// table in a scratch schema instead.
	if _, err := db.Writer().Exec(ctx, `DROP TABLE IF EXISTS copy_probe`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Writer().Exec(ctx, `CREATE TABLE copy_probe (n int)`); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = db.Writer().Exec(context.Background(), `DROP TABLE IF EXISTS copy_probe`) }()
	count, err := db.Writer().CopyFrom(ctx, pgx.Identifier{"copy_probe"}, []string{"n"}, rows)
	if err != nil || count != 2 {
		t.Fatalf("copy = %d %v", count, err)
	}

	batch := &pgx.Batch{}
	batch.Queue("SELECT count(*) FROM copy_probe")
	results := db.Writer().SendBatch(ctx, batch)
	var total int
	if err := results.QueryRow().Scan(&total); err != nil || total != 2 {
		t.Fatalf("batch row = %d %v", total, err)
	}
	if err := results.Close(); err != nil {
		t.Errorf("batch close = %v", err)
	}
	if err := results.Close(); err != nil {
		t.Errorf("second batch close = %v", err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := db.Writer().CopyFrom(cancelled, pgx.Identifier{"copy_probe"}, []string{"n"}, pgx.CopyFromRows([][]any{{3}})); err == nil {
		t.Error("cancelled copy must fail")
	}
	failed := db.Writer().SendBatch(cancelled, &pgx.Batch{})
	if err := failed.Close(); err == nil {
		t.Error("cancelled batch must report its failure on close")
	}
}

func TestHealthValues(t *testing.T) {
	boom := errors.New("down")
	healthy := Health{{Pool: "writer"}, {Pool: "reader-0"}}
	if !healthy.OK() || healthy.Degraded() || len(healthy.Failed()) != 0 {
		t.Errorf("healthy = %+v", healthy)
	}
	degraded := Health{{Pool: "writer"}, {Pool: "reader-0", Err: boom}}
	if !degraded.OK() || !degraded.Degraded() || len(degraded.Failed()) != 1 {
		t.Errorf("degraded = %+v failed=%+v", degraded, degraded.Failed())
	}
	dead := Health{{Pool: "writer", Err: boom}, {Pool: "reader-0", Err: boom}}
	if dead.OK() || len(dead.Failed()) != 2 {
		t.Errorf("dead = %+v", dead)
	}
	var empty Health
	if !empty.OK() {
		t.Errorf("empty = %+v", empty)
	}
}
