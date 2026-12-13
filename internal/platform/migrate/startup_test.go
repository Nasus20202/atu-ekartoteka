package migrate

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/cenkalti/backoff/v7"
	"go.uber.org/zap"
)

// fastPolicy retries without real waiting so the tests stay quick.
var fastPolicy = []backoff.RetryOption{
	backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)),
	backoff.WithMaxElapsedTime(time.Second),
}

func TestRunWithRetry(t *testing.T) {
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
	if err != nil || calls != 3 {
		t.Errorf("retries until the database answers: calls=%d err=%v", calls, err)
	}

	calls = 0
	err = runWithRetry(context.Background(), logger, func() (Result, error) {
		calls++
		return Result{}, unreachable
	}, backoff.WithBackOff(backoff.NewConstantBackOff(time.Millisecond)), backoff.WithMaxElapsedTime(20*time.Millisecond))
	if !errors.Is(err, backoff.ErrMaxElapsedTime) || calls < 2 {
		t.Errorf("gives up once the elapsed time is spent: calls=%d err=%v", calls, err)
	}

	for _, permanent := range []error{&ApplyError{Name: "m", Err: unreachable}, ErrSchemaNotEmpty} {
		calls = 0
		err = runWithRetry(context.Background(), logger, func() (Result, error) {
			calls++
			return Result{}, permanent
		}, fastPolicy...)
		if !errors.Is(err, permanent) || calls != 1 {
			t.Errorf("%T must not be retried: calls=%d err=%v", permanent, calls, err)
		}
	}
}

func TestApplyErrorAndRunWithRetryAborts(t *testing.T) {
	cause := errors.New("syntax error")
	err := &ApplyError{Name: "20260101_init.sql", Err: cause}
	if err.Error() != "migration 20260101_init.sql failed to apply: syntax error" {
		t.Errorf("Error() = %q", err.Error())
	}
	if !errors.Is(err, cause) {
		t.Error("Unwrap must expose the cause")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if err := RunWithRetry(ctx, "postgresql://127.0.0.1:1/nope", zap.NewNop()); err == nil {
		t.Error("unreachable database with a cancelled context must fail")
	}
}
