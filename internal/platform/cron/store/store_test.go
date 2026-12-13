package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

const (
	replicas          = 20
	schedulerReplicas = 3
	everySecond       = "* * * * * *"
	everyHour         = "0 * * * *"
	observe           = 3500 * time.Millisecond
	minRuns           = 2
)

func count(t *testing.T, db *dbtest.Database, where string, args ...any) int {
	t.Helper()
	var n int
	err := db.DB.Writer().QueryRow(context.Background(), `SELECT count(*) FROM "CronRun" WHERE `+where, args...).Scan(&n)
	require.NoError(t, err)
	return n
}

// Each replica is an independent set of connection pools on the same database.
func TestExactlyOneOfManyReplicasClaimsARun(t *testing.T) {
	db := dbtest.Shared(t)
	ctx := context.Background()
	key := "e2e:claim:" + time.Now().UTC().Format(time.RFC3339Nano)

	stores := make([]*store.Queries, replicas)
	for index := range stores {
		stores[index] = store.OnWriter(db.Open(t))
	}

	results := make(chan bool, replicas)
	var start sync.WaitGroup
	start.Add(1)
	for _, replica := range stores {
		go func() {
			start.Wait()
			claimed, err := cron.ClaimRun(ctx, replica, key)
			assert.NoError(t, err, "claim: %v", err)
			results <- claimed
		}()
	}
	start.Done()

	won := 0
	for range replicas {
		if <-results {
			won++
		}
	}
	assert.Equal(t, 1, won, "%d replicas claimed the run", won)
	assert.Equal(t, 1, count(t, db, `"key" = $1`, key), "%d replicas claimed the run", won)
}

func TestALaterReplicaCannotClaimAClaimedRun(t *testing.T) {
	db := dbtest.Shared(t)
	ctx := context.Background()
	key := "e2e:late:" + time.Now().UTC().Format(time.RFC3339Nano)
	first, late := store.OnWriter(db.Open(t)), store.OnWriter(db.Open(t))

	claimed, err := cron.ClaimRun(ctx, first, key)
	require.NoError(t, err, "first claim: %v %v", claimed, err)
	require.True(t, claimed, "first claim: %v %v", claimed, err)
	for range 2 {
		claimed, err := cron.ClaimRun(ctx, late, key)
		require.NoError(t, err, "late claim: %v %v", claimed, err)
		assert.False(t, claimed, "late claim: %v %v", claimed, err)
	}
	// Different jobs and the next scheduled time are independent runs.
	for _, other := range []string{"job-a:2026-11-05T10:00:00.000Z", "job-b:2026-11-05T10:00:00.000Z", "job-a:2026-11-05T11:00:00.000Z"} {
		claimed, err := cron.ClaimRun(ctx, first, other)
		require.NoError(t, err, "claim %s: %v %v", other, claimed, err)
		assert.True(t, claimed, "claim %s: %v %v", other, claimed, err)
	}
}

func TestReplicasRunningEverySecondExecuteEachRunOnce(t *testing.T) {
	logtest.Start(t)
	db := dbtest.Shared(t)
	const jobName = "e2e-replicas:job"
	var mu sync.Mutex
	executions := 0

	schedulers := make([]*cron.Scheduler, schedulerReplicas)
	for index := range schedulers {
		scheduler, err := cron.NewScheduler(store.OnWriter(db.Open(t)), logging.New("cron.scheduler"))
		require.NoError(t, err)
		schedulers[index] = scheduler
		err = scheduler.ScheduleTask(jobName, everySecond, func(context.Context) error {
			mu.Lock()
			executions++
			mu.Unlock()
			return nil
		})
		require.NoError(t, err)
	}
	time.Sleep(observe)
	for _, scheduler := range schedulers {
		scheduler.StopAll()
	}
	time.Sleep(300 * time.Millisecond) // claims in flight settle

	mu.Lock()
	defer mu.Unlock()
	claimed := count(t, db, `"key" LIKE $1`, jobName+":%")
	assert.GreaterOrEqual(t, executions, minRuns, "executions=%d claimed=%d", executions, claimed)
	assert.Equal(t, executions, claimed, "executions=%d claimed=%d", executions, claimed)

	// The stored key is "<name>:<scheduled time as ISO with milliseconds>".
	var malformed int
	_ = db.DB.Writer().QueryRow(context.Background(),
		`SELECT count(*) FROM "CronRun" WHERE "key" LIKE $1 AND "key" !~ $2`,
		jobName+":%", `^e2e-replicas:job:\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.000Z$`).Scan(&malformed)
	assert.Equal(t, 0, malformed, "%d keys do not have the run key format", malformed)
}

func TestWinningAClaimRemovesClaimsOlderThanTheRetentionPeriod(t *testing.T) {
	logtest.Start(t)
	db := dbtest.Shared(t)
	ctx := context.Background()
	now := time.Now()
	insert := `INSERT INTO "CronRun" ("key", "claimedAt") VALUES ($1, $2)`
	for key, claimedAt := range map[string]time.Time{
		"e2e-prune:old":    now.Add(-cron.RunRetention - time.Minute),
		"e2e-prune:recent": now.Add(-cron.RunRetention + time.Minute),
	} {
		_, err := db.DB.Writer().Exec(ctx, insert, key, claimedAt)
		require.NoError(t, err)
	}

	locker, err := cron.NewRunLocker(store.OnWriter(db.DB), everyHour, logging.New("cron.locker"))
	require.NoError(t, err)
	_, err = locker.Lock(ctx, "e2e-prune")
	require.NoError(t, err, "first lock: %v", err)
	assert.Equal(t, 0, count(t, db, `"key" = 'e2e-prune:old'`), "only claims older than the retention period must be removed")
	assert.Equal(t, 1, count(t, db, `"key" = 'e2e-prune:recent'`), "only claims older than the retention period must be removed")
	assert.Equal(t, 2, count(t, db, `"key" LIKE 'e2e-prune:%'`), "only claims older than the retention period must be removed")

	// A lost claim prunes nothing: the same hourly run is already claimed.
	_, err = db.DB.Writer().Exec(ctx, insert, "e2e-prune:old", now.Add(-cron.RunRetention-time.Minute))
	require.NoError(t, err)
	_, err = locker.Lock(ctx, "e2e-prune")
	require.Error(t, err, "second lock of the same run must fail")
	assert.Equal(t, 1, count(t, db, `"key" = 'e2e-prune:old'`), "a lost claim must not prune")
}

func TestPruneDeletesOnlyRunsOlderThanTheRetentionPeriod(t *testing.T) {
	db := dbtest.New(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 20, 0, 0, 0, 0, time.UTC)
	for key, claimedAt := range map[string]time.Time{
		"old":    now.Add(-cron.RunRetention - time.Millisecond),
		"recent": now.Add(-cron.RunRetention + time.Millisecond),
		"fresh":  now,
	} {
		_, err := db.DB.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key", "claimedAt") VALUES ($1, $2)`, key, claimedAt)
		require.NoError(t, err)
	}

	deleted, err := cron.PruneRuns(ctx, store.OnWriter(db.DB), now)
	require.NoError(t, err, "PruneRuns: %d %v", deleted, err)
	require.Equal(t, int64(1), deleted, "PruneRuns: %d %v", deleted, err)
	assert.Equal(t, 2, count(t, db, `"key" IN ('fresh', 'recent')`), "fresh and recent claims must stay")
	assert.Equal(t, 2, count(t, db, `TRUE`), "fresh and recent claims must stay")
}

func TestAStoreFailureIsNotReportedAsAClaim(t *testing.T) {
	db := dbtest.New(t)
	closed := db.Open(t)
	closed.Close()
	claimed, err := cron.ClaimRun(context.Background(), store.OnWriter(closed), "job:x")
	require.Error(t, err, "a failed insert must be an error, got %v %v", claimed, err)
	assert.False(t, claimed, "a failed insert must be an error, got %v %v", claimed, err)
}
