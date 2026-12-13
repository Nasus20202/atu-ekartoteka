package store

import (
	"math"
	"testing"
)

func TestClampOffset(t *testing.T) {
	if got := clampOffset(-5); got != 0 {
		t.Errorf("negative = %d", got)
	}
	if got := clampOffset(0); got != 0 {
		t.Errorf("zero = %d", got)
	}
	if got := clampOffset(42); got != 42 {
		t.Errorf("plain = %d", got)
	}
	if got := clampOffset(math.MaxInt64); got != math.MaxInt32 {
		t.Errorf("overflow = %d", got)
	}
}
