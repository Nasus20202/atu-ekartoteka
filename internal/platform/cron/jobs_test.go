package cron

import (
	"context"
	"testing"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

// Every job the application registers must be scheduled with a schedule that
// parses and has a next run.
func TestInitializeJobsSchedulesEveryRegisteredJob(t *testing.T) {
	logtest.Start(t)
	scheduler := newTestScheduler(t, newFakeRunStore(), clockwork.NewFakeClockAt(at(2026, 11, 5, 10, 0, 0)))
	jobs := Jobs{
		CleanupExpiredVerifications:     func(context.Context) error { return nil },
		CleanupExpiredPasswordResets:    func(context.Context) error { return nil },
		CleanupExpiredVoteConfirmations: func(context.Context) error { return nil },
	}
	err := InitializeJobs(scheduler, jobs, logging.New("cron.init"))
	require.NoError(t, err)
	for _, name := range []string{JobCleanupVerifications, JobCleanupPasswordResets, JobCleanupVoteConfirmations} {
		_, ok := scheduler.jobs[name]
		assert.True(t, ok, "job %s is not scheduled", name)
	}
	err = gocron.NewDefaultCron(true).IsValid(EveryHour, time.UTC, time.Now())
	require.NoError(t, err, "EveryHour: %v", err)
}
