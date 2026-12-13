// Package cronclaims runs the claiming of scheduled runs against the database
// in DATABASE_URL for e2e/cron, each replica on its own connection pool, and
// prints the outcome as one JSON line:
//
//	bin/e2etool cron claim <key> <replicas>       {"claimed": [true, false, ...]}
//	bin/e2etool cron schedule <job> <replicas> <ms> {"executions": 3}
//	bin/e2etool cron should-run <key>             {"allowed": true}
//	bin/e2etool cron retention                    {"retentionMs": 604800000}
package cronclaims

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

const (
	usage = "usage: cron claim <key> <replicas> | cron schedule <job> <replicas> <ms> | cron should-run <key> | cron retention"
	// everySecond is the schedule of the replicas in `schedule`.
	everySecond = "* * * * * *"
	// settle lets claims in flight finish after the schedulers stop.
	settle = 300 * time.Millisecond
)

var errUsage = errors.New(usage)

// Run dispatches the subcommand in args[0].
func Run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	ctx := context.Background()
	var result any
	var err error
	switch {
	case args[0] == "claim" && len(args) == 3:
		result, err = claim(ctx, args[1], args[2])
	case args[0] == "schedule" && len(args) == 4:
		result, err = schedule(ctx, args[1], args[2], args[3])
	case args[0] == "should-run" && len(args) == 2:
		result, err = shouldRun(ctx, args[1])
	case args[0] == "retention" && len(args) == 1:
		result = map[string]int64{"retentionMs": cron.RunRetentionMS}
	default:
		return errUsage
	}
	if err != nil {
		return fmt.Errorf("cron: %w", err)
	}
	return json.NewEncoder(stdout).Encode(result)
}

// replicas opens one single-connection pool per replica.
func replicas(ctx context.Context, countText string) ([]*database.DB, error) {
	count, err := strconv.Atoi(countText)
	if err != nil || count < 1 {
		return nil, errUsage
	}
	pools := make([]*database.DB, 0, count)
	for range count {
		db, err := database.Open(ctx, database.Config{URL: os.Getenv("DATABASE_URL"), MaxConns: 1})
		if err != nil {
			closeAll(pools)
			return nil, err
		}
		pools = append(pools, db)
	}
	return pools, nil
}

func closeAll(pools []*database.DB) {
	for _, db := range pools {
		db.Close()
	}
}

func claim(ctx context.Context, key, count string) (any, error) {
	pools, err := replicas(ctx, count)
	if err != nil {
		return nil, err
	}
	defer closeAll(pools)

	claimed := make([]bool, len(pools))
	errs := make([]error, len(pools))
	var wg sync.WaitGroup
	for index, db := range pools {
		wg.Go(func() {
			claimed[index], errs[index] = claimAndPrune(ctx, store.OnWriter(db), key)
		})
	}
	wg.Wait()
	return map[string][]bool{"claimed": claimed}, errors.Join(errs...)
}

// claimAndPrune mirrors the scheduler locker: a winning claim also prunes
// claims older than the retention period. The plain ClaimRun used here by
// the replicas would never prune, so a won claim must do it explicitly.
func claimAndPrune(ctx context.Context, runStore cron.RunStore, key string) (bool, error) {
	claimed, err := cron.ClaimRun(ctx, runStore, key)
	if err != nil || !claimed {
		return claimed, err
	}
	_, _ = cron.PruneRuns(ctx, runStore, time.Now())
	return claimed, nil
}

func schedule(ctx context.Context, job, count, observeText string) (any, error) {
	observe, err := strconv.Atoi(observeText)
	if err != nil || observe < 1 {
		return nil, errUsage
	}
	pools, err := replicas(ctx, count)
	if err != nil {
		return nil, err
	}
	defer closeAll(pools)

	quiet := zap.NewNop()
	var mu sync.Mutex
	executions := 0
	schedulers := make([]*cron.Scheduler, 0, len(pools))
	for _, db := range pools {
		scheduler, err := cron.NewScheduler(store.OnWriter(db), quiet)
		if err != nil {
			return nil, err
		}
		err = scheduler.ScheduleTask(job, everySecond, func(context.Context) error {
			mu.Lock()
			executions++
			mu.Unlock()
			return nil
		})
		if err != nil {
			return nil, err
		}
		schedulers = append(schedulers, scheduler)
	}
	time.Sleep(time.Duration(observe) * time.Millisecond)
	for _, scheduler := range schedulers {
		scheduler.StopAll()
	}
	time.Sleep(settle)

	mu.Lock()
	defer mu.Unlock()
	return map[string]int{"executions": executions}, nil
}

func shouldRun(ctx context.Context, key string) (any, error) {
	pools, err := replicas(ctx, "1")
	if err != nil {
		return nil, err
	}
	defer closeAll(pools)
	allowed, err := claimAndPrune(ctx, store.OnWriter(pools[0]), key)
	return map[string]bool{"allowed": allowed}, err
}
