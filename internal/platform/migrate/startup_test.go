package migrate

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cenkalti/backoff/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// fastPolicy retries without real waiting so the tests stay quick.
var fastPolicy = []backoff.RetryOption{
	backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)),
	backoff.WithMaxElapsedTime(time.Second),
}

func TestRunWithRetry(t *testing.T) {
	t.Parallel()
	logger := zap.NewNop()
	unreachable := errors.New("connection refused")

	calls := 0
	err := runWithRetry(context.Background(), logger, func() (Result, error) {
		calls++
		if calls < 3 {
			return Result{}, unreachable
		}
		return Result{}, nil
	}, fastPolicy...)
	require.NoError(t, err, "retries until the database answers: calls=%d err=%v", calls, err)
	assert.Equal(t, 3, calls, "retries until the database answers: calls=%d err=%v", calls, err)

	calls = 0
	err = runWithRetry(context.Background(), logger, func() (Result, error) {
		calls++
		return Result{}, unreachable
	}, backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)), backoff.WithMaxElapsedTime(20*time.Millisecond))
	require.ErrorIs(t, err, backoff.ErrMaxElapsedTime, "gives up once the elapsed time is spent: calls=%d err=%v", calls, err)
	assert.GreaterOrEqual(t, calls, 2, "gives up once the elapsed time is spent: calls=%d err=%v", calls, err)

	for _, permanent := range []error{&ApplyError{Name: "m", Err: unreachable}, ErrSchemaNotEmpty} {
		calls = 0
		err = runWithRetry(context.Background(), logger, func() (Result, error) {
			calls++
			return Result{}, permanent
		}, fastPolicy...)
		require.ErrorIs(t, err, permanent, "%T must not be retried: calls=%d err=%v", permanent, calls, err)
		assert.Equal(t, 1, calls, "%T must not be retried: calls=%d err=%v", permanent, calls, err)
	}
}

func TestApplyErrorAndRunWithRetryAborts(t *testing.T) {
	t.Parallel()
	cause := errors.New("syntax error")
	err := &ApplyError{Name: "20260101_init.sql", Err: cause}
	assert.Equal(t, "migration 20260101_init.sql failed to apply: syntax error", err.Error(), "Error() = %q", err.Error())
	require.ErrorIs(t, err, cause, "Unwrap must expose the cause")

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err2 := RunWithRetry(ctx, "postgresql://127.0.0.1:1/nope", zap.NewNop())
	require.Error(t, err2, "unreachable database with a cancelled context must fail")
}
