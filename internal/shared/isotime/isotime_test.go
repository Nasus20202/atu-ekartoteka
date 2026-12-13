package isotime

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormat(t *testing.T) {
	t.Parallel()
	warsaw := time.FixedZone("CET", 3600)
	cases := []struct {
		in   time.Time
		want string
	}{
		{time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC), "2025-01-02T03:04:05.000Z"},
		{time.Date(2025, 1, 2, 4, 4, 5, 123456789, warsaw), "2025-01-02T03:04:05.123Z"},
	}
	for _, c := range cases {
		got := Format(c.in)
		assert.Equal(t, c.want, got, "Format = %q, want %q", got, c.want)
	}
}

func TestJSON(t *testing.T) {
	t.Parallel()
	type payload struct {
		At   Time  `json:"at"`
		Done *Time `json:"done"`
	}
	when := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	out, err := json.Marshal(payload{At: Time(when), Done: Ptr(nil)})
	require.NoError(t, err)
	require.JSONEq(t, `{"at":"2025-01-02T03:04:05.000Z","done":null}`, string(out), "got %s", out)
	var back payload
	err = json.Unmarshal(out, &back)
	require.NoError(t, err, "round trip: %v %v", back, err)
	require.True(t, time.Time(back.At).Equal(when), "round trip: %v %v", back, err)
}

func TestPtr(t *testing.T) {
	t.Parallel()
	assert.Nil(t, Ptr(nil), "nil must stay nil")
	when := time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC)
	got := Ptr(&when)
	assert.NotNil(t, got, "ptr = %v", got)
	assert.True(t, time.Time(*got).Equal(when), "ptr = %v", got)
}

func TestUnmarshalJSONRejectsNonStrings(t *testing.T) {
	t.Parallel()
	var when Time
	err := json.Unmarshal([]byte(`42`), &when)
	require.Error(t, err, "a numeric time must be rejected")
	err = json.Unmarshal([]byte(`"not-a-date"`), &when)
	require.Error(t, err, "a malformed time must be rejected")
	err = json.Unmarshal([]byte(`"2025-01-15T10:30:00Z"`), &when)
	require.NoError(t, err, "valid time = %v", err)
}
