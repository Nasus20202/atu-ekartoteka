package telemetry

import (
	"context"
	"sync"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

// CountRefreshInterval is how often the cached row counts and voting counts
// are read from the database.
const CountRefreshInterval = 30 * time.Second

// startRefresher runs update once, synchronously, then every interval until
// the returned stop is called or ctx ends. Updates never overlap. The counts
// run untraced: they belong to no request and would only add parentless
// query spans to the traces.
func startRefresher(ctx context.Context, interval time.Duration, update func(context.Context)) (stop func()) {
	ctx = untraced.Mark(ctx)
	update(ctx)

	ctx, cancel := context.WithCancel(ctx)
	var done sync.WaitGroup
	done.Add(1)
	go func() {
		defer done.Done()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				update(ctx)
			}
		}
	}()
	return func() {
		cancel()
		done.Wait()
	}
}
