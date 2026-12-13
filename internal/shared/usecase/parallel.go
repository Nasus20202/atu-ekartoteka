package usecase

import (
	"context"

	"golang.org/x/sync/errgroup"
)

// RunAll runs every fn concurrently and returns the first error; the first
// failure cancels the context given to the rest. It is for independent reads
// a use case would otherwise issue one after another, where the queries do
// not depend on each other's results.
func RunAll(ctx context.Context, fns ...func(context.Context) error) error {
	group, ctx := errgroup.WithContext(ctx)
	for _, fn := range fns {
		group.Go(func() error { return fn(ctx) })
	}
	return group.Wait()
}
