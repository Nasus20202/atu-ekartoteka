package cron

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func TestZapLoggerAdapterLevels(_ *testing.T) {
	logger := zapLogger{sugar: logging.New("cron.test").Sugar()}
	logger.Debug("debug message", "key", "value")
	logger.Info("info message")
	logger.Warn("warn message")
	logger.Error("error message")
}

func TestStopJobsAndEmptyInitialize(t *testing.T) {
	logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))
	err := InitializeJobs(scheduler, Jobs{}, logging.New("cron.init"))
	require.NoError(t, err)
	assert.Equal(t, 0, len(scheduler.jobs), "nil tasks must not be scheduled: %v", scheduler.jobs)
	StopJobs(scheduler, logging.New("cron.init"))
}

func TestNewSchedulerAndNewRunLockerConstructors(t *testing.T) {
	scheduler, err := NewScheduler(newFakeRunStore(), logging.New("cron.scheduler"))
	require.NoError(t, err)
	scheduler.StopAll()

	locker, err := NewRunLocker(newFakeRunStore(), EveryHour, logging.New("cron.scheduler"))
	require.NoError(t, err, "valid locker = %v %v", locker, err)
	require.NotNil(t, locker, "valid locker = %v %v", locker, err)
	_, err = NewRunLocker(newFakeRunStore(), "not a schedule", logging.New("cron.scheduler"))
	assert.NotNil(t, err, "invalid schedule must be refused")
	_, err = NewRunLocker(newFakeRunStore(), "0 0 32 13 *", logging.New("cron.scheduler"))
	assert.NotNil(t, err, "impossible schedule must be refused")
}

func TestClaimFailureIsLoggedAsError(t *testing.T) {
	capture := logtest.Start(t)
	store := newFakeRunStore()
	store.claimErr = errors.New("store down")
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	scheduler := newTestScheduler(t, store, clock)
	err := scheduler.ScheduleTask("claim-fails", hourly, noop)
	require.NoError(t, err)
	advance(t, clock, time.Hour, 1)
	eventually(t, "claim failure log", func() bool {
		return len(capture.Find(t, "Scheduled run skipped, claim failed")) == 1
	})
}

func TestPanickingTaskIsLogged(t *testing.T) {
	capture := logtest.Start(t)
	clock := clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0))
	scheduler := newTestScheduler(t, newFakeRunStore(), clock)
	err := scheduler.ScheduleTask("panics", hourly, func(context.Context) error {
		panic("kaboom")
	})
	require.NoError(t, err)
	advance(t, clock, time.Hour, 1)
	eventually(t, "panic log", func() bool {
		return len(capture.Find(t, "Scheduled task panicked")) >= 1
	})
	got := capture.Find(t, "Scheduled task panicked")[0]
	assert.Equal(t, "kaboom", got["panic"], "panic log = %v", got)
}

func TestStopAllTwiceDoesNotPanic(t *testing.T) {
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))
	scheduler.StopAll()
	scheduler.StopAll()
}
