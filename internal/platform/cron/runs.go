package cron

import (
	"context"
	"time"
)

const msPerDay = 24 * 60 * 60 * 1000

// Claims are kept for a week, far longer than any clock skew between replicas.
const (
	RunRetentionDays = 7
	RunRetentionMS   = RunRetentionDays * msPerDay
	RunRetention     = RunRetentionMS * time.Millisecond
)

// slotLayout is the ISO form of a scheduled time inside a run key. Keys already
// stored in the CronRun table use it, so it must not change.
const slotLayout = "2006-01-02T15:04:05.000Z"

// RunStore is the CronRun table: the store package implements it.
type RunStore interface {
	// ClaimCronRun inserts the key unless it exists and returns the number
	// of rows created (INSERT .. ON CONFLICT DO NOTHING).
	ClaimCronRun(ctx context.Context, key string) (int64, error)
	// PruneCronRuns deletes the claims made before the given time.
	PruneCronRuns(ctx context.Context, before time.Time) (int64, error)
}

// ClaimRun claims a scheduled run. The key is the primary key, so exactly one
// insert of it creates the row; every other caller, concurrent or later, gets
// false.
func ClaimRun(ctx context.Context, store RunStore, key string) (bool, error) {
	count, err := store.ClaimCronRun(ctx, key)
	if err != nil {
		return false, err
	}
	return count == 1, nil
}

// PruneRuns deletes the claims older than the retention period.
func PruneRuns(ctx context.Context, store RunStore, now time.Time) (int64, error) {
	return store.PruneCronRuns(ctx, now.Add(-RunRetention))
}

// RunKey is the claim key of one scheduled run, shared by every replica: the
// task name and the scheduled time.
func RunKey(name string, slot time.Time) string {
	return name + ":" + slot.UTC().Format(slotLayout)
}
