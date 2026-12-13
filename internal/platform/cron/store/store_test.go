package store_test

import (
	"context"
	"sync"
	"testing"
	"time"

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
	if err := db.DB.Writer().QueryRow(context.Background(), `SELECT count(*) FROM "CronRun" WHERE `+where, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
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
			if err != nil {
				t.Errorf("claim: %v", err)
			}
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
	if won != 1 || count(t, db, `"key" = $1`, key) != 1 {
		t.Errorf("%d replicas claimed the run", won)
	}
}

func TestALaterReplicaCannotClaimAClaimedRun(t *testing.T) {
	db := dbtest.Shared(t)
	ctx := context.Background()
	key := "e2e:late:" + time.Now().UTC().Format(time.RFC3339Nano)
	first, late := store.OnWriter(db.Open(t)), store.OnWriter(db.Open(t))

	if claimed, err := cron.ClaimRun(ctx, first, key); err != nil || !claimed {
		t.Fatalf("first claim: %v %v", claimed, err)
	}
	for range 2 {
		if claimed, err := cron.ClaimRun(ctx, late, key); err != nil || claimed {
			t.Errorf("late claim: %v %v", claimed, err)
		}
	}
	// Different jobs and the next scheduled time are independent runs.
	for _, other := range []string{"job-a:2026-11-05T10:00:00.000Z", "job-b:2026-11-05T10:00:00.000Z", "job-a:2026-11-05T11:00:00.000Z"} {
		if claimed, err := cron.ClaimRun(ctx, first, other); err != nil || !claimed {
			t.Errorf("claim %s: %v %v", other, claimed, err)
		}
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
		if err != nil {
			t.Fatal(err)
		}
		schedulers[index] = scheduler
		err = scheduler.ScheduleTask(jobName, everySecond, func(context.Context) error {
			mu.Lock()
			executions++
			mu.Unlock()
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	time.Sleep(observe)
	for _, scheduler := range schedulers {
		scheduler.StopAll()
	}
	time.Sleep(300 * time.Millisecond) // claims in flight settle

	mu.Lock()
	defer mu.Unlock()
	claimed := count(t, db, `"key" LIKE $1`, jobName+":%")
	if executions < minRuns || claimed != executions {
		t.Errorf("executions=%d claimed=%d", executions, claimed)
	}

	// The stored key is "<name>:<scheduled time as ISO with milliseconds>".
	var malformed int
	_ = db.DB.Writer().QueryRow(context.Background(),
		`SELECT count(*) FROM "CronRun" WHERE "key" LIKE $1 AND "key" !~ $2`,
		jobName+":%", `^e2e-replicas:job:\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.000Z$`).Scan(&malformed)
	if malformed != 0 {
		t.Errorf("%d keys do not have the run key format", malformed)
	}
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
		if _, err := db.DB.Writer().Exec(ctx, insert, key, claimedAt); err != nil {
			t.Fatal(err)
		}
	}

	locker, err := cron.NewRunLocker(store.OnWriter(db.DB), everyHour, logging.New("cron.locker"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Lock(ctx, "e2e-prune"); err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if count(t, db, `"key" = 'e2e-prune:old'`) != 0 || count(t, db, `"key" = 'e2e-prune:recent'`) != 1 || count(t, db, `"key" LIKE 'e2e-prune:%'`) != 2 {
		t.Error("only claims older than the retention period must be removed")
	}

	// A lost claim prunes nothing: the same hourly run is already claimed.
	if _, err := db.DB.Writer().Exec(ctx, insert, "e2e-prune:old", now.Add(-cron.RunRetention-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := locker.Lock(ctx, "e2e-prune"); err == nil {
		t.Fatal("second lock of the same run must fail")
	}
	if count(t, db, `"key" = 'e2e-prune:old'`) != 1 {
		t.Error("a lost claim must not prune")
	}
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
		if _, err := db.DB.Writer().Exec(ctx, `INSERT INTO "CronRun" ("key", "claimedAt") VALUES ($1, $2)`, key, claimedAt); err != nil {
			t.Fatal(err)
		}
	}

	deleted, err := cron.PruneRuns(ctx, store.OnWriter(db.DB), now)
	if err != nil || deleted != 1 {
		t.Fatalf("PruneRuns: %d %v", deleted, err)
	}
	if count(t, db, `"key" IN ('fresh', 'recent')`) != 2 || count(t, db, `TRUE`) != 2 {
		t.Error("fresh and recent claims must stay")
	}
}

func TestAStoreFailureIsNotReportedAsAClaim(t *testing.T) {
	db := dbtest.New(t)
	closed := db.Open(t)
	closed.Close()
	if claimed, err := cron.ClaimRun(context.Background(), store.OnWriter(closed), "job:x"); err == nil || claimed {
		t.Errorf("a failed insert must be an error, got %v %v", claimed, err)
	}
}
