package untraced_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

func TestMarkAndIs(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	assert.False(t, untraced.Is(ctx), "plain context must not be marked")
	marked := untraced.Mark(ctx)
	assert.True(t, untraced.Is(marked), "marked context must report untraced")
	assert.False(t, untraced.Is(ctx), "marking must not mutate the parent context")
	child := context.WithValue(marked, struct{ k string }{"k"}, "v")
	assert.True(t, untraced.Is(child), "children of a marked context stay marked")
}
