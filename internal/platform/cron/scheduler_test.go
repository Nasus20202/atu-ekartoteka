package cron

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	t.Cleanup(scheduler.StopAll)
	return scheduler
}

// advance moves the fake clock forward once the given number of timers is
// armed, so the tick is not passed before the scheduler is waiting for it.
func advance(t *testing.T, clock *clockwork.FakeClock, by time.Duration, timers int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), waitTimeout)
	defer cancel()
	err := clock.BlockUntilContext(ctx, timers)
	require.NoError(t, err, "scheduler did not arm %d timer(s): %v", timers, err)
	clock.Advance(by)
}

func eventually(t *testing.T, what string, condition func() bool) {
	t.Helper()
	deadline := time.Now().Add(waitTimeout)
	for !condition() {
		require.False(t, time.Now().After(deadline), "timed out waiting for %s", what)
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
	require.NoError(t, err)

	advance(t, clock, 30*time.Minute, 1)
	time.Sleep(settleTime)
	require.Equal(t, int64(0), runs.Load(), "the task ran before its tick")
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
		err := newTestScheduler(t, store, clock).ScheduleTask("job", hourly, count)
		require.NoError(t, err)
	}

	advance(t, clock, time.Hour, replicas)
	eventually(t, "the 11:00 run", func() bool { return runs.Load() >= 1 })
	time.Sleep(settleTime)
	require.Equal(t, int64(1), runs.Load(), "runs after one tick = %d, want 1", runs.Load())

	advance(t, clock, time.Hour, replicas)
	eventually(t, "the 12:00 run", func() bool { return runs.Load() >= 2 })
	time.Sleep(settleTime)
	assert.Equal(t, int64(2), runs.Load(), "runs after two ticks = %d, want 2", runs.Load())
}

func TestInvalidScheduleIsRejected(t *testing.T) {
	capture := logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))

	err := scheduler.ScheduleTask("bad-task", "not-a-cron", noop)
	assert.NotNil(t, err, "invalid expression: %v", err)
	assert.True(t, strings.HasPrefix(err.Error(), `invalid cron schedule "not-a-cron": `), "invalid expression: %v", err)
	invalid := capture.Find(t, "Invalid cron schedule")
	assert.Equal(t, 1, len(invalid), "invalid schedule log: %s", capture.String())
	assert.Equal(t, "bad-task", invalid[0]["task"], "invalid schedule log: %s", capture.String())
	assert.Equal(t, "not-a-cron", invalid[0]["schedule"], "invalid schedule log: %s", capture.String())
	assert.Equal(t, "error", invalid[0]["level"], "invalid schedule log: %s", capture.String())

	// A schedule that never fires is rejected too.
	err = scheduler.ScheduleTask("never", "0 0 31 2 *", noop)
	assert.NotNil(t, err, "February 31st must not be accepted")
}

func TestSixFieldScheduleAddsSeconds(t *testing.T) {
	logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))
	err := scheduler.ScheduleTask("every-second", "* * * * * *", noop)
	assert.NoError(t, err, "six fields with seconds: %v", err)
}

func TestReschedulingATaskReplacesIt(t *testing.T) {
	capture := logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))

	err := scheduler.ScheduleTask("task", hourly, noop)
	require.NoError(t, err)
	err = scheduler.ScheduleTask("task", "0 0 * * *", noop)
	require.NoError(t, err)
	got := len(capture.Find(t, "Stopped existing task"))
	assert.Equal(t, 1, got, "replacements logged = %d, want 1", got)
	got = len(scheduler.jobs)
	assert.Equal(t, 1, got, "tasks after replacement = %d, want 1", got)
}

func TestFailedRunIsLoggedWithItsDuration(t *testing.T) {
	capture := logtest.Start(t)
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	scheduler := newTestScheduler(t, newFakeRunStore(), clock)
	err := scheduler.ScheduleTask("failing", hourly, func(context.Context) error {
		return errors.New("boom")
	})
	require.NoError(t, err)

	advance(t, clock, time.Hour, 1)
	eventually(t, "the failure log", func() bool { return len(capture.Find(t, "Scheduled task failed")) == 1 })
	failed := capture.Find(t, "Scheduled task failed")[0]
	errorFields, _ := failed["error"].(map[string]any)
	assert.Equal(t, "failing", failed["task"], "failure log: %v", failed)
	assert.Equal(t, "boom", errorFields["message"], "failure log: %v", failed)
	assert.NotNil(t, failed["duration"], "failure log: %v", failed)
}
