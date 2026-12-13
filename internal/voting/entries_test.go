package voting

import (
	"encoding/json"
	"testing"
)

func TestObjectEntriesShapes(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{``, 0},
		{`{`, 0},
		{`42`, 0},
		{`"text"`, 0},
		{`null`, 0},
		{`[]`, 0},
		{`{}`, 0},
		{`[1,`, 0},
		{`{"a":1,`, 0},
		{`{} garbage`, 0},
		{`{"a":1}`, 1},
		{`[10,20,30]`, 3},
	}
	for _, tc := range cases {
		if got := objectEntries(json.RawMessage(tc.raw)); len(got) != tc.want {
			t.Errorf("%q: %d entries, want %d (%+v)", tc.raw, len(got), tc.want, got)
		}
	}

	// Duplicate keys keep the first position with the last value; array
	// indices sort numerically before string keys.
	entries := objectEntries(json.RawMessage(`{"b":1,"2":"two","a":2,"b":3,"10":"ten"}`))
	if len(entries) != 4 {
		t.Fatalf("entries = %+v", entries)
	}
	byKey := map[string]any{}
	for _, e := range entries {
		byKey[e.key] = e.value
	}
	if byKey["b"] != float64(3) {
		t.Errorf("duplicate b = %v, want last value 3", byKey["b"])
	}
	if entries[0].key != "2" || entries[1].key != "10" {
		t.Errorf("numeric keys first: %+v", entries)
	}

	array := objectEntries(json.RawMessage(`["zero","one"]`))
	if len(array) != 2 || array[0].key != "0" || array[1].value != "one" {
		t.Errorf("array = %+v", array)
	}
}

func TestArrayIndexEdges(t *testing.T) {
	for key, want := range map[string]bool{
		"0": true, "42": true, "4294967294": true, "4294967295": false,
		"01": false, "-1": false, "x": false, "": false, "99999999999999999999999": false,
	} {
		if _, ok := arrayIndex(key); ok != want {
			t.Errorf("arrayIndex(%q) ok = %v, want %v", key, ok, want)
		}
	}
}
