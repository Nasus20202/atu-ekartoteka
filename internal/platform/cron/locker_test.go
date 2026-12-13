package cron

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

const hourly = "0 * * * *"

func at(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC)
}

func mustCron(t *testing.T, schedule string) gocron.Cron {
	t.Helper()
	parsed := gocron.NewDefaultCron(true)
	err := parsed.IsValid(schedule, time.UTC, at(2026, 11, 5, 0, 0, 0))
	require.NoError(t, err, "%q: %v", schedule, err)
	return parsed
}

func TestLatestSlot(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		schedule string
		now      time.Time
		want     time.Time
	}{
		{"on the tick", hourly, at(2026, 11, 5, 11, 0, 0), at(2026, 11, 5, 11, 0, 0)},
		{"a few milliseconds after the tick", hourly, at(2026, 11, 5, 11, 0, 0).Add(7 * time.Millisecond), at(2026, 11, 5, 11, 0, 0)},
		{"between ticks", hourly, at(2026, 11, 5, 11, 30, 0), at(2026, 11, 5, 11, 0, 0)},
		{"forty minutes late", hourly, at(2026, 11, 5, 11, 40, 0), at(2026, 11, 5, 11, 0, 0)},
		{"every second, fractional", "* * * * * *", at(2026, 11, 5, 10, 0, 0).Add(500 * time.Millisecond), at(2026, 11, 5, 10, 0, 0)},
		{"daily before the slot", "0 2 * * *", at(2026, 11, 5, 1, 0, 0), at(2026, 11, 4, 2, 0, 0)},
		{"leap day, years apart", "0 0 29 2 *", at(2026, 11, 5, 0, 0, 0), at(2024, 2, 29, 0, 0, 0)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := latestSlot(mustCron(t, c.schedule), c.now)
			assert.NoError(t, err, "latestSlot(%q, %v) = %v, %v; want %v", c.schedule, c.now, got, err, c.want)
			assert.True(t, got.Equal(c.want), "latestSlot(%q, %v) = %v, %v; want %v", c.schedule, c.now, got, err, c.want)
		})
	}
}

func TestLockClaimsEachRunOnce(t *testing.T) {
	t.Parallel()
	store := newFakeRunStore()
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0))
	ctx := context.Background()
	locker := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())
	replica := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())

	_, err := locker.Lock(ctx, "job")
	require.NoError(t, err, "first claim of the run: %v", err)
	_, err = replica.Lock(ctx, "job")
	assert.True(t, errors.Is(err, errClaimedElsewhere), "another replica claimed the same run: %v", err)
	_, err = locker.Lock(ctx, "other-job")
	assert.NoError(t, err, "another job has its own run: %v", err)

	clock.Advance(time.Hour)
	_, err = replica.Lock(ctx, "job")
	assert.NoError(t, err, "the next tick is a new run: %v", err)
	got := store.countPrefix("job:")
	assert.Equal(t, 2, got, "claims for job = %d, want one per tick", got)
}

func TestLockFailsClosedWhenTheClaimFails(t *testing.T) {
	t.Parallel()
	store := newFakeRunStore()
	store.claimErr = errors.New("database unavailable")
	locker := newRunLocker(store, mustCron(t, hourly), clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())

	lock, err := locker.Lock(context.Background(), "job")
	assert.NotNil(t, err, "a failed claim must be an error that is not a skip: %v", err)
	assert.False(t, errors.Is(err, errClaimedElsewhere), "a failed claim must be an error that is not a skip: %v", err)
	assert.Nil(t, lock, "a failed claim must be an error that is not a skip: %v", err)
}

func TestLockPrunesClaimsPastRetentionOnlyWhenItWins(t *testing.T) {
	t.Parallel()
	store := newFakeRunStore()
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0))
	store.rows["old:claim"] = clock.Now().Add(-RunRetention - time.Hour)
	store.rows["recent:claim"] = clock.Now().Add(-RunRetention + time.Hour)
	locker := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())
	ctx := context.Background()

	_, err := locker.Lock(ctx, "job")
	require.NoError(t, err)
	_, kept := store.rows["old:claim"]
	assert.False(t, kept, "the winning replica must prune the claim past retention")
	_, kept = store.rows["recent:claim"]
	assert.True(t, kept, "a claim inside retention must stay")
}

type neverCron struct{}

func (neverCron) Next(time.Time) time.Time { return time.Time{} }

func (neverCron) IsValid(string, *time.Location, time.Time) error { return nil }

func TestLatestSlotFailsWhenScheduleNeverFires(t *testing.T) {
	t.Parallel()
	_, err := latestSlot(neverCron{}, at(2026, 11, 5, 11, 0, 0))
	assert.True(t, errors.Is(err, errNoSlot), "latestSlot = %v, want errNoSlot", err)
	locker := newRunLocker(newFakeRunStore(), neverCron{}, clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())
	_, err = locker.Lock(context.Background(), "job")
	assert.True(t, errors.Is(err, errNoSlot), "Lock = %v, want errNoSlot", err)
}

func TestLockSucceedsWhenPruneFails(t *testing.T) {
	t.Parallel()
	store := newFakeRunStore()
	store.pruneErr = errors.New("prune unavailable")
	locker := newRunLocker(store, mustCron(t, hourly), clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())
	lock, err := locker.Lock(context.Background(), "job")
	require.NoError(t, err, "lock with failing prune = %v %v, want the claim to stand", lock, err)
	require.NotNil(t, lock, "lock with failing prune = %v %v, want the claim to stand", lock, err)
}
