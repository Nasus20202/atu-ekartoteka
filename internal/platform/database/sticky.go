package database

import "context"

type stickyWriterKey struct{}

// WithStickyWriter marks a request context whose reads must go to the
// writer (set by the read-your-writes middleware after a mutation).
func WithStickyWriter(ctx context.Context) context.Context {
	return context.WithValue(ctx, stickyWriterKey{}, true)
}

// StickyWriter reports whether the context is marked sticky to the writer.
func StickyWriter(ctx context.Context) bool {
	sticky, _ := ctx.Value(stickyWriterKey{}).(bool)
	return sticky
}
