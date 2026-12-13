package cron

import (
	"context"
	"errors"

	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// zapLogger adapts zap to the logger that gocron writes to.
type zapLogger struct {
	sugar *zap.SugaredLogger
}

func (l zapLogger) Debug(msg string, args ...any) { l.sugar.Debugw(msg, args...) }
func (l zapLogger) Info(msg string, args ...any)  { l.sugar.Infow(msg, args...) }
func (l zapLogger) Warn(msg string, args ...any)  { l.sugar.Warnw(msg, args...) }
func (l zapLogger) Error(msg string, args ...any) { l.sugar.Errorw(msg, args...) }

// timed runs the task and logs its outcome with the duration. Failures are
// logged here rather than by an error listener, so the line carries the
// duration too.
func (s *Scheduler) timed(name string, task Task) func(context.Context) error {
	return func(ctx context.Context) error {
		started := s.clock.Now()
		err := task(ctx)
		duration := s.clock.Now().Sub(started).Milliseconds()
		if err != nil {
			s.logger.Error("Scheduled task failed", zap.Any("task", name), zap.Int64("duration", duration), zap.Error(err))
			return err
		}
		s.logger.Info("Scheduled task completed successfully", zap.Any("task", name), zap.Int64("duration", duration))
		return nil
	}
}

// eventListeners log the runs that never reach the task and the panics. A run
// skipped because another replica holds its claim is information; a claim that
// failed is an error.
func (s *Scheduler) eventListeners() []gocron.EventListener {
	return []gocron.EventListener{
		gocron.AfterJobRunsWithPanic(func(_ uuid.UUID, name string, recovered any) {
			s.logger.Error("Scheduled task panicked", zap.Any("task", name), zap.Any("panic", recovered))
		}),
		gocron.AfterLockError(func(_ uuid.UUID, name string, err error) {
			if errors.Is(err, errClaimedElsewhere) {
				s.logger.Info("Scheduled run claimed elsewhere, skipped", zap.Any("task", name))
				return
			}
			s.logger.Error("Scheduled run skipped, claim failed", zap.Any("task", name), zap.Error(err))
		}),
	}
}
