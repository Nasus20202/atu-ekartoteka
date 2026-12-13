package sorting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestToggle(t *testing.T) {
	t.Parallel()
	cases := []struct {
		current *State
		want    State
	}{
		{nil, State{"name", Asc}},
		{&State{"email", Desc}, State{"name", Asc}},
		{&State{"name", Asc}, State{"name", Desc}},
		{&State{"name", Desc}, State{"name", Asc}},
	}
	for _, c := range cases {
		got := Toggle(c.current, "name")
		assert.Equal(t, c.want, got, "Toggle(%v) = %v, want %v", c.current, got, c.want)
	}
}

func TestIsDirection(t *testing.T) {
	t.Parallel()
	require.True(t, IsDirection("asc"), "IsDirection")
	require.True(t, IsDirection("desc"), "IsDirection")
	require.False(t, IsDirection("up"), "IsDirection")
}
