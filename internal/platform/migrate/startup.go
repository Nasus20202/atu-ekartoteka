package migrate

import (
	"context"
	"errors"
	"time"

	"github.com/cenkalti/backoff/v7"
	"go.uber.org/zap"
)

// startupMaxElapsed bounds how long start-up waits for the database, which
// may still be starting when the application does.
const startupMaxElapsed = 2 * time.Minute

// RunWithRetry runs the migrations before the server starts, retrying with
// exponential backoff while the database is not reachable. A failed
// migration or a refused history is not retried: repeating it cannot succeed.
func RunWithRetry(ctx context.Context, databaseURL string, logger *zap.Logger) error {
	return runWithRetry(ctx, logger, func() (Result, error) {
		return Run(ctx, databaseURL, logger)
	},
		backoff.WithBackOff(backoff.NewExponentialBackOff()),
		backoff.WithMaxElapsedTime(startupMaxElapsed),
	)
}

func runWithRetry(ctx context.Context, logger *zap.Logger, run func() (Result, error), policy ...backoff.RetryOption) error {
	logger.Info("RUN_MIGRATIONS_ON_STARTUP is enabled; applying migrations")

	options := append([]backoff.RetryOption{
		backoff.WithNotify(func(err error, next time.Duration) {
			logger.Warn("Migration attempt failed; waiting for the database to become available",
				zap.Duration("retryIn", next), zap.Error(err))
		}),
	}, policy...)
	result, err := backoff.Retry(ctx, func() (Result, error) {
		result, err := run()
		if isPermanent(err) {
			return result, backoff.Permanent(err)
		}
		return result, err
	}, options...)
	if err != nil {
		return err
	}
	logger.Info("Migrations applied successfully", zap.Int("applied", len(result.Applied)), zap.Int("total", result.Total))
	return nil
}

func isPermanent(err error) bool {
	var apply *ApplyError
	return errors.As(err, &apply) || errors.Is(err, ErrSchemaNotEmpty)
}
