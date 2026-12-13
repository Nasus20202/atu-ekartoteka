package apartments

import (
	"testing"
)

func TestIsAssignableTo(t *testing.T) {
	user := "u1"
	other := "u2"
	for _, c := range []struct {
		occupant Occupant
		want     bool
	}{{Occupant{}, true}, {Occupant{&user}, true}, {Occupant{&other}, false}} {
		if got := IsAssignableTo(c.occupant, "u1"); got != c.want {
			t.Errorf("%+v = %v", c.occupant, got)
		}
	}
}

func TestCountAvailability(t *testing.T) {
	user, other := "u1", "u2"
	got := CountAvailability([]Occupant{{}, {&user}, {&other}, {&other}}, "u1")
	if got.Found != 4 || got.OccupiedByOthers != 2 {
		t.Errorf("got %+v", got)
	}
	if got := CountAvailability(nil, "u1"); got.Found != 0 || got.OccupiedByOthers != 0 {
		t.Errorf("empty: %+v", got)
	}
}

func TestSearchShapes(t *testing.T) {
	if !BuildSearch("").IsEmpty() {
		t.Error("an empty text restricts nothing")
	}
	search := BuildSearch("ul. Testowa 1/2B")
	if len(search.BuildingAnyOf) != 2 || search.NumberContains != "2B" {
		t.Errorf("%+v", search)
	}
}
