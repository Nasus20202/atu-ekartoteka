package usecase

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunAllRunsEverything(t *testing.T) {
	var ran atomic.Int32
	err := RunAll(context.Background(),
		func(context.Context) error { ran.Add(1); return nil },
		func(context.Context) error { ran.Add(1); return nil },
	)
	if err != nil || ran.Load() != 2 {
		t.Errorf("ran %d, err %v; want 2, nil", ran.Load(), err)
	}
	if err := RunAll(context.Background()); err != nil {
		t.Errorf("no functions: %v", err)
	}
}

func TestRunAllReturnsFirstErrorAndCancelsTheRest(t *testing.T) {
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
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	select {
	case <-cancelled:
	case <-time.After(5 * time.Second):
		t.Error("the sibling was not cancelled")
	}
}
