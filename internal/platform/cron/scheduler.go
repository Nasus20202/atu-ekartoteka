// Package cron runs scheduled tasks inside the application process. Every
// replica schedules every task, but each scheduled run is claimed in the
// database and executed by the one replica that wins the claim.
package cron

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/go-co-op/gocron/v2"
	"github.com/jonboulle/clockwork"
	"go.uber.org/zap"
)

// stopTimeout bounds how long StopAll waits for runs in flight.
const stopTimeout = 10 * time.Second

// Task is a scheduled job.
type Task func(ctx context.Context) error

// Scheduler is the internal cron scheduler.
type Scheduler struct {
	inner  gocron.Scheduler
	store  RunStore
	clock  clockwork.Clock
	logger *zap.Logger

	mu   sync.Mutex
	jobs map[string]gocron.Job
}

// NewScheduler creates a started scheduler whose runs are claimed in the
// store. The logger is named cron.scheduler.
func NewScheduler(store RunStore, logger *zap.Logger) (*Scheduler, error) {
	return newScheduler(store, logger, clockwork.NewRealClock())
}

func newScheduler(store RunStore, logger *zap.Logger, clock clockwork.Clock) (*Scheduler, error) {
	inner, err := gocron.NewScheduler(
		gocron.WithClock(clock),
		gocron.WithLocation(time.UTC),
		gocron.WithLogger(zapLogger{sugar: logger.Sugar()}),
		gocron.WithStopTimeout(stopTimeout),
	)
	if err != nil {
		return nil, fmt.Errorf("create scheduler: %w", err)
	}
	inner.Start()
	return &Scheduler{inner: inner, store: store, clock: clock, logger: logger, jobs: map[string]gocron.Job{}}, nil
}

// ScheduleTask schedules a task under a unique name with a cron expression
// (for example "0 2 * * *" for daily at 2 AM). Six fields add seconds. A task
// of the same name is replaced.
func (s *Scheduler) ScheduleTask(name, schedule string, task Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if existing, ok := s.jobs[name]; ok {
		if err := s.inner.RemoveJob(existing.ID()); err != nil {
			return fmt.Errorf("replace task %q: %w", name, err)
		}
		delete(s.jobs, name)
		s.logger.Info("Stopped existing task", zap.Any("task", name))
	}

	parsed := gocron.NewDefaultCron(true)
	if err := parsed.IsValid(schedule, time.UTC, s.clock.Now()); err != nil {
		s.logger.Error("Invalid cron schedule", zap.Any("task", name), zap.Any("schedule", schedule))
		return fmt.Errorf("invalid cron schedule %q: %w", schedule, err)
	}
	job, err := s.inner.NewJob(
		gocron.CronJob(schedule, true),
		gocron.NewTask(s.timed(name, task)),
		gocron.WithName(name),
		gocron.WithSingletonMode(gocron.LimitModeReschedule),
		gocron.WithDistributedJobLocker(newRunLocker(s.store, parsed, s.clock, s.logger)),
		gocron.WithEventListeners(s.eventListeners()...),
	)
	if err != nil {
		return fmt.Errorf("schedule task %q: %w", name, err)
	}
	s.jobs[name] = job
	s.logger.Info("Scheduled task registered", zap.Any("task", name), zap.Any("schedule", schedule))
	return nil
}

// StopAll stops every task and waits up to stopTimeout for the runs in flight.
// A stopped scheduler cannot be started again.
func (s *Scheduler) StopAll() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.inner.Shutdown(); err != nil {
		s.logger.Error("Failed to stop scheduler", zap.Error(err))
		return
	}
	s.jobs = map[string]gocron.Job{}
	s.logger.Info("All tasks stopped")
}
