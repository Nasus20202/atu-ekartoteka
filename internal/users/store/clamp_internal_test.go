package store

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClampOffset(t *testing.T) {
	t.Parallel()
	got := clampOffset(-5)
	assert.Equal(t, int32(0), got, "negative = %d", got)
	got = clampOffset(0)
	assert.Equal(t, int32(0), got, "zero = %d", got)
	got = clampOffset(42)
	assert.Equal(t, int32(42), got, "plain = %d", got)
	got = clampOffset(math.MaxInt64)
	assert.Equal(t, int32(math.MaxInt32), got, "overflow = %d", got)
}
