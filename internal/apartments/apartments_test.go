package apartments

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsAssignableTo(t *testing.T) {
	t.Parallel()
	user := "u1"
	other := "u2"
	for _, c := range []struct {
		occupant Occupant
		want     bool
	}{{Occupant{}, true}, {Occupant{&user}, true}, {Occupant{&other}, false}} {
		got := IsAssignableTo(c.occupant, "u1")
		assert.Equal(t, c.want, got, "%+v = %v", c.occupant, got)
	}
}

func TestCountAvailability(t *testing.T) {
	t.Parallel()
	user, other := "u1", "u2"
	got := CountAvailability([]Occupant{{}, {&user}, {&other}, {&other}}, "u1")
	assert.Equal(t, 4, got.Found, "got %+v", got)
	assert.Equal(t, 2, got.OccupiedByOthers, "got %+v", got)
	got = CountAvailability(nil, "u1")
	assert.Equal(t, 0, got.Found, "empty: %+v", got)
	assert.Equal(t, 0, got.OccupiedByOthers, "empty: %+v", got)
}

func TestSearchShapes(t *testing.T) {
	t.Parallel()
	assert.True(t, BuildSearch("").IsEmpty(), "an empty text restricts nothing")
	search := BuildSearch("ul. Testowa 1/2B")
	assert.Equal(t, 2, len(search.BuildingAnyOf), "%+v", search)
	assert.Equal(t, "2B", search.NumberContains, "%+v", search)
}
