package cron

import (
	"context"
	"errors"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
	"go.uber.org/zap"
)

// errClaimedElsewhere reports a run that another replica has claimed. It is a
// skip, not a failure.
var errClaimedElsewhere = errors.New("scheduled run claimed by another replica")

// errNoSlot reports that a schedule has no run within the lookback window.
var errNoSlot = errors.New("no scheduled run within the lookback window")

// claimTimeout bounds one claim, so a database that hangs makes the run skip
// instead of leaving it waiting.
const claimTimeout = 30 * time.Second

// slotLookback bounds the search for the latest run. The longest gap between
// two runs is eight years, when a leap day is skipped.
const (
	daysPerLookbackYear = 366
	slotLookback        = 9 * daysPerLookbackYear * 24 * time.Hour
	firstLookbackWindow = time.Second
)

// runLocker lets only the replica that claims a run execute it. gocron passes
// just the job name to Lock, so the locker works out the run itself: the latest
// scheduled time at or before the clock reading. Replicas fire at that time, so
// they all name the same run, and the primary key of the claim lets one of them
// win.
type runLocker struct {
	store    RunStore
	schedule gocron.Cron
	clock    clockwork.Clock
	logger   *zap.Logger
}

// NewRunLocker returns the locker of a schedule that claims its runs in the
// store. The schedule is validated the way the scheduler validates it.
func NewRunLocker(store RunStore, schedule string, logger *zap.Logger) (gocron.Locker, error) {
	parsed := gocron.NewDefaultCron(true)
	if err := parsed.IsValid(schedule, time.UTC, time.Now()); err != nil {
		return nil, err
	}
	return newRunLocker(store, parsed, clockwork.NewRealClock(), logger), nil
}

func newRunLocker(store RunStore, schedule gocron.Cron, clock clockwork.Clock, logger *zap.Logger) *runLocker {
	return &runLocker{store: store, schedule: schedule, clock: clock, logger: logger}
}

// claimedRun is the lock of a run this replica claimed. The claim row is the
// record of the run, so there is nothing to release.
type claimedRun struct{}

func (claimedRun) Unlock(context.Context) error { return nil }

// Lock claims the run that is due now. An error means this replica does not
// execute the run: gocron skips it and reports the error.
func (l *runLocker) Lock(ctx context.Context, name string) (gocron.Lock, error) {
	slot, err := latestSlot(l.schedule, l.clock.Now())
	if err != nil {
		return nil, err
	}
	claimCtx, cancel := context.WithTimeout(ctx, claimTimeout)
	defer cancel()

	claimed, err := ClaimRun(claimCtx, l.store, RunKey(name, slot))
	if err != nil {
		return nil, err
	}
	if !claimed {
		return nil, errClaimedElsewhere
	}
	if _, err := PruneRuns(claimCtx, l.store, l.clock.Now()); err != nil {
		l.logger.Warn("Failed to prune old cron runs", zap.Error(err))
	}
	return claimedRun{}, nil
}

// latestSlot returns the latest scheduled time at or before now. It looks back
// in windows that double in length, so a run is found in a few steps however
// far apart the runs are.
func latestSlot(schedule gocron.Cron, now time.Time) (time.Time, error) {
	for window := firstLookbackWindow; window <= slotLookback; window *= 2 {
		slot := schedule.Next(now.Add(-window))
		if slot.IsZero() || slot.After(now) {
			continue
		}
		for {
			next := schedule.Next(slot)
			if next.IsZero() || next.After(now) {
				return slot, nil
			}
			slot = next
		}
	}
	return time.Time{}, errNoSlot
}
