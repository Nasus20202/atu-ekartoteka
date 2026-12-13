package cuid

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	t.Parallel()
	shape := regexp.MustCompile(`^[a-z][0-9a-z]{23}$`)
	seen := map[string]bool{}
	for range 5000 {
		id := New()
		require.True(t, shape.MatchString(id), "unexpected shape %q", id)
		require.False(t, seen[id], "duplicate %q", id)
		seen[id] = true
	}
}
