// Package untraced marks work that must not produce spans: the requests the
// HTTP middleware ignores (health probes) and everything they run, as the JS
// suppressTracing context did. It has no dependencies, so the HTTP
// middleware and the SQL tracer share it without importing each other.
package untraced

import "context"

type key struct{}

// Mark returns a context whose work is not traced.
func Mark(ctx context.Context) context.Context {
	return context.WithValue(ctx, key{}, true)
}

// Is reports whether ctx was marked.
func Is(ctx context.Context) bool {
	marked, _ := ctx.Value(key{}).(bool)
	return marked
}
