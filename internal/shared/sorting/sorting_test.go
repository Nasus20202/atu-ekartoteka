package sorting

import "testing"

func TestToggle(t *testing.T) {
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
		if got := Toggle(c.current, "name"); got != c.want {
			t.Errorf("Toggle(%v) = %v, want %v", c.current, got, c.want)
		}
	}
}

func TestIsDirection(t *testing.T) {
	if !IsDirection("asc") || !IsDirection("desc") || IsDirection("up") {
		t.Fatal("IsDirection")
	}
}
