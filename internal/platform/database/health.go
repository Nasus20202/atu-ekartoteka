package database

import (
	"context"
	"errors"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	healthQuery = `SELECT "id" FROM "User" LIMIT 1`
	// healthTimeout bounds one check, so a hung database is a failed probe
	// and not a probe that never answers.
	healthTimeout = 5 * time.Second

	writerPoolName   = "writer"
	readerPoolPrefix = "reader-"
)

// PoolHealth is the result of the health query on one pool.
type PoolHealth struct {
	// Pool is "writer" or "reader-<n>" (0-based), in the order of DATABASE_REPLICA_URLS.
	Pool string
	Err  error
}

// Health is the result of checking every pool.
type Health []PoolHealth

// OK reports that the writer answered. A failing reader does not fail the
// check: reads fall back to the writer, so the app keeps serving (degraded).
func (h Health) OK() bool {
	return len(h) == 0 || h[0].Err == nil
}

// Degraded reports that a reader failed while the writer answered.
func (h Health) Degraded() bool {
	for _, pool := range h[1:] {
		if pool.Err != nil {
			return true
		}
	}
	return false
}

// Failed lists the pools that did not answer.
func (h Health) Failed() []PoolHealth {
	failed := []PoolHealth{}
	for _, pool := range h {
		if pool.Err != nil {
			failed = append(failed, pool)
		}
	}
	return failed
}

// Check confirms that the writer and every reader answer a query; it reads at
// most one row on each.
func (db *DB) Check(ctx context.Context) Health {
	ctx, cancel := context.WithTimeout(ctx, healthTimeout)
	defer cancel()

	pools := append([]*pool{db.writer}, db.readers...)
	health := make(Health, len(pools))
	var wait sync.WaitGroup
	for index, checked := range pools {
		name := writerPoolName
		if index > 0 {
			name = readerPoolPrefix + strconv.Itoa(index-1)
		}
		wait.Go(func() {
			health[index] = PoolHealth{Pool: name, Err: checkPool(ctx, checked)}
		})
	}
	wait.Wait()
	return health
}

func checkPool(ctx context.Context, checked *pool) error {
	// The probe goes to this pool itself, never through the read fallback.
	rows, err := checked.query(ctx, healthQuery)
	if err != nil {
		return err
	}
	var id string
	err = rowFromRows{rows}.Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
