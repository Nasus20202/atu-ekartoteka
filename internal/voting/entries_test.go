package voting

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestObjectEntriesShapes(t *testing.T) {
	t.Parallel()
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
		got := objectEntries(json.RawMessage(tc.raw))
		assert.Equal(t, tc.want, len(got), "%q: %d entries, want %d (%+v)", tc.raw, len(got), tc.want, got)
	}

	// Duplicate keys keep the first position with the last value; array
	// indices sort numerically before string keys.
	entries := objectEntries(json.RawMessage(`{"b":1,"2":"two","a":2,"b":3,"10":"ten"}`))
	require.Equal(t, 4, len(entries), "entries = %+v", entries)
	byKey := map[string]any{}
	for _, e := range entries {
		byKey[e.key] = e.value
	}
	assert.Equal(t, float64(3), byKey["b"], "duplicate b = %v, want last value 3", byKey["b"])
	assert.Equal(t, "2", entries[0].key, "numeric keys first: %+v", entries)
	assert.Equal(t, "10", entries[1].key, "numeric keys first: %+v", entries)

	array := objectEntries(json.RawMessage(`["zero","one"]`))
	assert.Equal(t, 2, len(array), "array = %+v", array)
	assert.Equal(t, "0", array[0].key, "array = %+v", array)
	assert.Equal(t, "one", array[1].value, "array = %+v", array)
}

func TestArrayIndexEdges(t *testing.T) {
	t.Parallel()
	for key, want := range map[string]bool{
		"0": true, "42": true, "4294967294": true, "4294967295": false,
		"01": false, "-1": false, "x": false, "": false, "99999999999999999999999": false,
	} {
		_, ok := arrayIndex(key)
		assert.Equal(t, want, ok, "arrayIndex(%q) ok = %v, want %v", key, ok, want)
	}
}
