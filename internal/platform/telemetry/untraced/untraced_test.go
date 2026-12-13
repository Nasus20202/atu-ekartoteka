package untraced_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

func TestMarkAndIs(t *testing.T) {
	ctx := context.Background()
	if untraced.Is(ctx) {
		t.Error("plain context must not be marked")
	}
	marked := untraced.Mark(ctx)
	if !untraced.Is(marked) {
		t.Error("marked context must report untraced")
	}
	if untraced.Is(ctx) {
		t.Error("marking must not mutate the parent context")
	}
	child := context.WithValue(marked, struct{ k string }{"k"}, "v")
	if !untraced.Is(child) {
		t.Error("children of a marked context stay marked")
	}
}
