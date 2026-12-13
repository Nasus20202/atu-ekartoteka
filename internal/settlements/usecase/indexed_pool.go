package usecase

import (
	"context"
	"runtime"
	"sync"
)

// runIndexed runs fn for every index with at most GOMAXPROCS workers,
// preserving order. The first error cancels the remaining work and is
// returned. Reading a printout and checking it against the current data
// are the expensive parts of an import preview, and both are safe to run
// concurrently, so batches use this pool instead of one file at a time.
func runIndexed[T any](ctx context.Context, count int, fn func(ctx context.Context, i int) (T, error)) ([]T, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	results := make([]T, count)
	sem := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)))
	var wg sync.WaitGroup
	var firstErr error
	var errOnce sync.Once
loop:
	for i := range count {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			value, err := fn(ctx, i)
			if err != nil {
				errOnce.Do(func() {
					firstErr = err
					cancel()
				})
				return
			}
			results[i] = value
		}()
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return results, nil
}
