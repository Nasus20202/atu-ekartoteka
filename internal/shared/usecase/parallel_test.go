package usecase

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestRunAllRunsEverything(t *testing.T) {
	t.Parallel()
	var ran atomic.Int32
	err := RunAll(context.Background(),
		func(context.Context) error { ran.Add(1); return nil },
		func(context.Context) error { ran.Add(1); return nil },
	)
	assert.NoError(t, err, "ran %d, err %v; want 2, nil", ran.Load(), err)
	assert.Equal(t, int32(2), ran.Load(), "ran %d, err %v; want 2, nil", ran.Load(), err)
	err = RunAll(context.Background())
	assert.NoError(t, err, "no functions: %v", err)
}

func TestRunAllReturnsFirstErrorAndCancelsTheRest(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	cancelled := make(chan struct{})
	err := RunAll(context.Background(),
		func(ctx context.Context) error {
			<-ctx.Done()
			close(cancelled)
			return ctx.Err()
		},
		func(context.Context) error { return boom },
	)
	require.True(t, errors.Is(err, boom), "err = %v, want boom", err)
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		assert.Fail(t, "the sibling was not cancelled")
	}
}
