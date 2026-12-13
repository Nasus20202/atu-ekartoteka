package voting

import (
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestParseDate(t *testing.T) {
	t.Parallel()
	// Local-time cases assume Europe/Warsaw, whatever the runner's zone is.
	loc, err := time.LoadLocation("Europe/Warsaw")
	require.NoError(t, err)
	previous := time.Local
	time.Local = loc
	defer func() { time.Local = previous }()

	valid := map[string]string{
		"2026-12-31T10:00:00.000Z":    "2026-12-31T10:00:00.000Z",
		"2026-12-31T10:00Z":           "2026-12-31T10:00:00.000Z",
		"2026-12-31T10:00:00.1Z":      "2026-12-31T10:00:00.100Z",
		"2026-12-31T10:00:00.123456Z": "2026-12-31T10:00:00.123Z",
		"2026-12-31T10:00:00+01:00":   "2026-12-31T09:00:00.000Z",
		"2026-12-31T10:00:00-00:00":   "2026-12-31T10:00:00.000Z",
		"2026-12-31":                  "2026-12-31T00:00:00.000Z",
		"2026-07-01T10:00":            "2026-07-01T08:00:00.000Z",
		"2026-12-31T1:00":             "2026-12-31T00:00:00.000Z",
		"2026-03-29T02:30":            "2026-03-29T01:30:00.000Z",
		"2026-10-25T02:30":            "2026-10-25T01:30:00.000Z",
		"2026":                        "2026-01-01T00:00:00.000Z",
		"2026-12":                     "2026-12-01T00:00:00.000Z",
	}
	for input, want := range valid {
		got, ok := parseDate(input)
		assert.True(t, ok, "%q = %v %v, want %s", input, got, ok, want)
		assert.Equal(t, want, got.UTC().Format("2006-01-02T15:04:05.000Z"), "%q = %v %v, want %s", input, got, ok, want)
	}
	for _, input := range []string{
		"", "jutro", "2026-13-01", "2026-00-10", "2026-12-32", "2026-02-30",
		"2026-12-31T24:00", "2026-12-31T10:60", "2026-12-31T10:00:60",
		"2026-12-31T25:00", "2026-12-31T10", "2026-12-31T10:00:00+01",
		"2026-12-31T10:00:00.Z", "2026-12-31T10:00:00+24:00",
		"20261231", "2026-W01", "2026-12-31T10:00:00+0100",
		"12/31/2026", "2026-1-1", "2026/12/31", "Dec 31 2026", "2026-07-1",
		" 2026-12-31", "2026-12-31 10:00",
	} {
		got, ok := parseDate(input)
		assert.False(t, ok, "%q should be invalid, got %v", input, got)
	}
	got, ok := parseDate("0099-01-01T00:00Z")
	assert.True(t, ok, "year 99: %v %v", got, ok)
	assert.Equal(t, 99, got.Year(), "year 99: %v %v", got, ok)
}
