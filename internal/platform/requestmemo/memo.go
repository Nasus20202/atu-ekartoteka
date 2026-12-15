// Package requestmemo keeps a value read from the database for the rest of
// one HTTP request, so checks that read the same row share one query. A new
// request starts empty, so every request still reads the database.
package requestmemo

import (
	"context"
	"sync"
)

type memoKey struct{}

type memo struct {
	mu     sync.Mutex
	values map[string]any
}

// With returns a context that memoizes reads for one request.
func With(ctx context.Context) context.Context {
	return context.WithValue(ctx, memoKey{}, &memo{values: map[string]any{}})
}

// Once returns the value that load reads for name. The first call of the
// request loads it, and later calls reuse it. Outside a request, which has no
// memo, every call loads.
func Once[T any](ctx context.Context, name string, load func() (T, error)) (T, error) {
	store, ok := ctx.Value(memoKey{}).(*memo)
	if !ok {
		return load()
	}
	store.mu.Lock()
	cached, found := store.values[name]
	store.mu.Unlock()
	if found {
		return cached.(T), nil
	}
	value, err := load()
	if err != nil {
		return value, err
	}
	store.mu.Lock()
	store.values[name] = value
	store.mu.Unlock()
	return value, nil
}
