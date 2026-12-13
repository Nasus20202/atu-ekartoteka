package cron

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

const (
	waitTimeout  = 5 * time.Second
	pollInterval = 5 * time.Millisecond
	settleTime   = 200 * time.Millisecond
)

func noop(context.Context) error { return nil }

func newTestScheduler(t *testing.T, store RunStore, clock clockwork.Clock) *Scheduler {
	t.Helper()
	scheduler, err := newScheduler(store, logging.New("cron.scheduler"), clock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(scheduler.StopAll)
	return scheduler
}

// advance moves the fake clock forward once the given number of timers is
// armed, so the tick is not passed before the scheduler is waiting for it.
func advance(t *testing.T, clock *clockwork.FakeClock, by time.Duration, timers int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), waitTimeout)
	defer cancel()
	if err := clock.BlockUntilContext(ctx, timers); err != nil {
		t.Fatalf("scheduler did not arm %d timer(s): %v", timers, err)
	}
	clock.Advance(by)
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for !condition() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(pollInterval)
	}
}

func TestScheduledTaskRunsOnItsTick(t *testing.T) {
	logtest.Start(t)
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	scheduler := newTestScheduler(t, newFakeRunStore(), clock)

	var runs atomic.Int64
	err := scheduler.ScheduleTask("job", hourly, func(context.Context) error {
		runs.Add(1)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	advance(t, clock, 30*time.Minute, 1)
	time.Sleep(settleTime)
	if runs.Load() != 0 {
		t.Fatal("the task ran before its tick")
	}
	advance(t, clock, 30*time.Minute, 1)
	eventually(t, "the 11:00 run", func() bool { return runs.Load() == 1 })
}

func TestTwoSchedulersSharingTheStoreRunEachTickOnce(t *testing.T) {
	logtest.Start(t)
	store := newFakeRunStore()
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	var runs atomic.Int64
	count := func(context.Context) error {
		runs.Add(1)
		return nil
	}
	const replicas = 2
	for range replicas {
		if err := newTestScheduler(t, store, clock).ScheduleTask("job", hourly, count); err != nil {
			t.Fatal(err)
		}
	}

	advance(t, clock, time.Hour, replicas)
	eventually(t, "the 11:00 run", func() bool { return runs.Load() >= 1 })
	time.Sleep(settleTime)
	if runs.Load() != 1 {
		t.Fatalf("runs after one tick = %d, want 1", runs.Load())
	}

	advance(t, clock, time.Hour, replicas)
	eventually(t, "the 12:00 run", func() bool { return runs.Load() >= 2 })
	time.Sleep(settleTime)
	if runs.Load() != 2 {
		t.Errorf("runs after two ticks = %d, want 2", runs.Load())
	}
}

func TestInvalidScheduleIsRejected(t *testing.T) {
	capture := logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))

	err := scheduler.ScheduleTask("bad-task", "not-a-cron", noop)
	if err == nil || !strings.HasPrefix(err.Error(), `invalid cron schedule "not-a-cron": `) {
		t.Errorf("invalid expression: %v", err)
	}
	invalid := capture.Find(t, "Invalid cron schedule")
	if len(invalid) != 1 || invalid[0]["task"] != "bad-task" || invalid[0]["schedule"] != "not-a-cron" || invalid[0]["level"] != "error" {
		t.Errorf("invalid schedule log: %s", capture.String())
	}

	// A schedule that never fires is rejected too.
	if err := scheduler.ScheduleTask("never", "0 0 31 2 *", noop); err == nil {
		t.Error("February 31st must not be accepted")
	}
}

func TestSixFieldScheduleAddsSeconds(t *testing.T) {
	logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))
	if err := scheduler.ScheduleTask("every-second", "* * * * * *", noop); err != nil {
		t.Errorf("six fields with seconds: %v", err)
	}
}

func TestReschedulingATaskReplacesIt(t *testing.T) {
	capture := logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))

	if err := scheduler.ScheduleTask("task", hourly, noop); err != nil {
		t.Fatal(err)
	}
	if err := scheduler.ScheduleTask("task", "0 0 * * *", noop); err != nil {
		t.Fatal(err)
	}
	if got := len(capture.Find(t, "Stopped existing task")); got != 1 {
		t.Errorf("replacements logged = %d, want 1", got)
	}
	if got := len(scheduler.jobs); got != 1 {
		t.Errorf("tasks after replacement = %d, want 1", got)
	}
}

func TestFailedRunIsLoggedWithItsDuration(t *testing.T) {
	capture := logtest.Start(t)
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	scheduler := newTestScheduler(t, newFakeRunStore(), clock)
	if err := scheduler.ScheduleTask("failing", hourly, func(context.Context) error {
		return errors.New("boom")
	}); err != nil {
		t.Fatal(err)
	}

	advance(t, clock, time.Hour, 1)
	eventually(t, "the failure log", func() bool { return len(capture.Find(t, "Scheduled task failed")) == 1 })
	failed := capture.Find(t, "Scheduled task failed")[0]
	errorFields, _ := failed["error"].(map[string]any)
	if failed["task"] != "failing" || errorFields["message"] != "boom" || failed["duration"] == nil {
		t.Errorf("failure log: %v", failed)
	}
}
