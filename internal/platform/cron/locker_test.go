package cron

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
	"go.uber.org/zap"
)

const hourly = "0 * * * *"

func at(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, time.UTC)
}

func mustCron(t *testing.T, schedule string) gocron.Cron {
	t.Helper()
	parsed := gocron.NewDefaultCron(true)
	if err := parsed.IsValid(schedule, time.UTC, at(2026, 11, 5, 0, 0, 0)); err != nil {
		t.Fatalf("%q: %v", schedule, err)
	}
	return parsed
}

func TestLatestSlot(t *testing.T) {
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
			if err != nil || !got.Equal(c.want) {
				t.Errorf("latestSlot(%q, %v) = %v, %v; want %v", c.schedule, c.now, got, err, c.want)
			}
		})
	}
}

func TestLockClaimsEachRunOnce(t *testing.T) {
	store := newFakeRunStore()
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0))
	ctx := context.Background()
	locker := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())
	replica := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())

	if _, err := locker.Lock(ctx, "job"); err != nil {
		t.Fatalf("first claim of the run: %v", err)
	}
	if _, err := replica.Lock(ctx, "job"); !errors.Is(err, errClaimedElsewhere) {
		t.Errorf("another replica claimed the same run: %v", err)
	}
	if _, err := locker.Lock(ctx, "other-job"); err != nil {
		t.Errorf("another job has its own run: %v", err)
	}

	clock.Advance(time.Hour)
	if _, err := replica.Lock(ctx, "job"); err != nil {
		t.Errorf("the next tick is a new run: %v", err)
	}
	if got := store.countPrefix("job:"); got != 2 {
		t.Errorf("claims for job = %d, want one per tick", got)
	}
}

func TestLockFailsClosedWhenTheClaimFails(t *testing.T) {
	store := newFakeRunStore()
	store.claimErr = errors.New("database unavailable")
	locker := newRunLocker(store, mustCron(t, hourly), clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())

	lock, err := locker.Lock(context.Background(), "job")
	if err == nil || errors.Is(err, errClaimedElsewhere) || lock != nil {
		t.Errorf("a failed claim must be an error that is not a skip: %v", err)
	}
}

func TestLockPrunesClaimsPastRetentionOnlyWhenItWins(t *testing.T) {
	store := newFakeRunStore()
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0))
	store.rows["old:claim"] = clock.Now().Add(-RunRetention - time.Hour)
	store.rows["recent:claim"] = clock.Now().Add(-RunRetention + time.Hour)
	locker := newRunLocker(store, mustCron(t, hourly), clock, zap.NewNop())
	ctx := context.Background()

	if _, err := locker.Lock(ctx, "job"); err != nil {
		t.Fatal(err)
	}
	if _, kept := store.rows["old:claim"]; kept {
		t.Error("the winning replica must prune the claim past retention")
	}
	if _, kept := store.rows["recent:claim"]; !kept {
		t.Error("a claim inside retention must stay")
	}
}

type neverCron struct{}

func (neverCron) Next(time.Time) time.Time { return time.Time{} }

func (neverCron) IsValid(string, *time.Location, time.Time) error { return nil }

func TestLatestSlotFailsWhenScheduleNeverFires(t *testing.T) {
	if _, err := latestSlot(neverCron{}, at(2026, 11, 5, 11, 0, 0)); !errors.Is(err, errNoSlot) {
		t.Errorf("latestSlot = %v, want errNoSlot", err)
	}
	locker := newRunLocker(newFakeRunStore(), neverCron{}, clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())
	if _, err := locker.Lock(context.Background(), "job"); !errors.Is(err, errNoSlot) {
		t.Errorf("Lock = %v, want errNoSlot", err)
	}
}

func TestLockSucceedsWhenPruneFails(t *testing.T) {
	store := newFakeRunStore()
	store.pruneErr = errors.New("prune unavailable")
	locker := newRunLocker(store, mustCron(t, hourly), clockwork.NewFakeClockAt(at(2026, 11, 5, 11, 0, 0)), zap.NewNop())
	lock, err := locker.Lock(context.Background(), "job")
	if err != nil || lock == nil {
		t.Fatalf("lock with failing prune = %v %v, want the claim to stand", lock, err)
	}
}
