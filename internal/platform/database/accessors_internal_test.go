package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbcontainer"
)

func openTestDB(t *testing.T, opts ...Option) (*DB, string) {
	t.Helper()
	url, err := dbcontainer.URL(context.Background())
	require.NoError(t, err)
	db, err := Open(context.Background(), Config{URL: url}, opts...)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	return db, url
}

func TestWithQueryTracerAndPoolAccessors(t *testing.T) {
	t.Parallel()
	names := []string{}
	db, _ := openTestDB(t, WithQueryTracer(func(name string) pgx.QueryTracer {
		names = append(names, name)
		return nil
	}))
	require.NotEmpty(t, names, "tracer pool names = %v", names)
	require.Equal(t, writerPoolName, names[0], "tracer pool names = %v", names)
	assert.NotNil(t, db.WriterPool(), "WriterPool must expose the primary pool")
	pools := db.Pools()
	assert.Len(t, pools, 1, "pools = %v", pools)
	assert.Equal(t, db.WriterPool(), pools[0], "pools = %v", pools)
	// The writer answers through the traced pool.
	var one int
	err := db.Writer().QueryRow(context.Background(), "SELECT 1").Scan(&one)
	require.NoError(t, err, "row = %d %v", one, err)
	assert.Equal(t, 1, one, "row = %d %v", one, err)
}

func TestTracerForWithoutTracer(t *testing.T) {
	t.Parallel()
	var settings options
	assert.Nil(t, settings.tracerFor("writer"), "no tracer configured must yield nil")
	settings.tracer = func(string) pgx.QueryTracer { return nil }
	assert.Nil(t, settings.tracerFor("writer"), "a nil-returning tracer must yield nil")
}

func TestInTxSerializableWithTimeout(t *testing.T) {
	t.Parallel()
	db, _ := openTestDB(t)
	committed := false
	err := db.InTx(context.Background(), func(ctx context.Context, tx Querier) error {
		committed = true
		_, execErr := tx.Exec(ctx, "SELECT 1")
		return execErr
	}, Serializable(), WithTimeout(5*time.Second))
	require.NoError(t, err, "serializable tx = %v committed=%v", err, committed)
	require.True(t, committed, "serializable tx = %v committed=%v", err, committed)
	boom := errors.New("boom")
	err = db.InTx(context.Background(), func(context.Context, Querier) error { return boom })
	require.ErrorIs(t, err, boom, "rollback err = %v", err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err = db.InTx(ctx, func(context.Context, Querier) error { return nil })
	require.Error(t, err, "cancelled transaction must fail")
}

func TestPoolCopyFromAndBatch(t *testing.T) {
	t.Parallel()
	db, _ := openTestDB(t)
	ctx := context.Background()
	_, err := db.Writer().Exec(ctx, `CREATE TEMP TABLE IF NOT EXISTS copy_probe (n int)`)
	require.NoError(t, err)
	rows := pgx.CopyFromRows([][]any{{1}, {2}})
	// TEMP tables live on one connection; the pool may switch, so use a real
	// table in a scratch schema instead.
	_, err = db.Writer().Exec(ctx, `DROP TABLE IF EXISTS copy_probe`)
	require.NoError(t, err)
	_, err = db.Writer().Exec(ctx, `CREATE TABLE copy_probe (n int)`)
	require.NoError(t, err)
	defer func() { _, _ = db.Writer().Exec(context.Background(), `DROP TABLE IF EXISTS copy_probe`) }()
	count, err := db.Writer().CopyFrom(ctx, pgx.Identifier{"copy_probe"}, []string{"n"}, rows)
	require.NoError(t, err, "copy = %d %v", count, err)
	require.Equal(t, int64(2), count, "copy = %d %v", count, err)

	batch := &pgx.Batch{}
	batch.Queue("SELECT count(*) FROM copy_probe")
	results := db.Writer().SendBatch(ctx, batch)
	var total int
	err = results.QueryRow().Scan(&total)
	require.NoError(t, err, "batch row = %d %v", total, err)
	require.Equal(t, 2, total, "batch row = %d %v", total, err)
	err = results.Close()
	require.NoError(t, err, "batch close = %v", err)
	err = results.Close()
	require.NoError(t, err, "second batch close = %v", err)

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	_, err = db.Writer().CopyFrom(cancelled, pgx.Identifier{"copy_probe"}, []string{"n"}, pgx.CopyFromRows([][]any{{3}}))
	require.Error(t, err, "cancelled copy must fail")
	failed := db.Writer().SendBatch(cancelled, &pgx.Batch{})
	err = failed.Close()
	require.Error(t, err, "cancelled batch must report its failure on close")
}

func TestHealthValues(t *testing.T) {
	t.Parallel()
	boom := errors.New("down")
	healthy := Health{{Pool: "writer"}, {Pool: "reader-0"}}
	assert.True(t, healthy.OK(), "healthy = %+v", healthy)
	assert.False(t, healthy.Degraded(), "healthy = %+v", healthy)
	assert.Empty(t, healthy.Failed(), "healthy = %+v", healthy)
	degraded := Health{{Pool: "writer"}, {Pool: "reader-0", Err: boom}}
	assert.True(t, degraded.OK(), "degraded = %+v failed=%+v", degraded, degraded.Failed())
	assert.True(t, degraded.Degraded(), "degraded = %+v failed=%+v", degraded, degraded.Failed())
	assert.Len(t, degraded.Failed(), 1, "degraded = %+v failed=%+v", degraded, degraded.Failed())
	dead := Health{{Pool: "writer", Err: boom}, {Pool: "reader-0", Err: boom}}
	assert.False(t, dead.OK(), "dead = %+v", dead)
	assert.Len(t, dead.Failed(), 2, "dead = %+v", dead)
	var empty Health
	assert.True(t, empty.OK(), "empty = %+v", empty)
}
