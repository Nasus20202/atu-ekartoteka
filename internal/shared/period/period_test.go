package period

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func local(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local)
}

func TestFromDate(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in   time.Time
		want string
	}{
		{local(2026, 5, 31), "202605"},
		{local(2026, 1, 15), "202601"},
		{local(2025, 12, 1), "202512"},
	}
	for _, c := range cases {
		got := FromDate(c.in)
		assert.Equal(t, c.want, got, "FromDate(%v) = %s, want %s", c.in, got, c.want)
	}
}

func TestFromMonthIndex(t *testing.T) {
	t.Parallel()
	require.Equal(t, "202601", FromMonthIndex(2026, 0), "zero-based month index")
	require.Equal(t, "202612", FromMonthIndex(2026, 11), "zero-based month index")
	require.Equal(t, "001", FromMonthIndex(0, 0), "year 0 = %s", FromMonthIndex(0, 0))
}

func TestBetween(t *testing.T) {
	t.Parallel()
	cases := []struct {
		start, end string
		want       []string
	}{
		{"202511", "202602", []string{"202511", "202512", "202601", "202602"}},
		{"202605", "202605", []string{"202605"}},
		{"202606", "202605", []string{}},
	}
	for _, c := range cases {
		got := Between(c.start, c.end)
		assert.Equal(t, c.want, got, "Between(%s, %s) = %v", c.start, c.end, got)
	}
}

func TestYearHelpers(t *testing.T) {
	t.Parallel()
	require.Equal(t, 2026, Year("202605"), "year helpers")
	require.Equal(t, "202501", YearStart(2025), "year helpers")
	require.Equal(t, "202512", YearEnd(2025), "year helpers")
	got := ToDate("202605")
	require.Equal(t, 2026, got.Year(), "ToDate = %v", got)
	require.EqualValues(t, 5, got.Month(), "ToDate = %v", got)
	require.Equal(t, 1, got.Day(), "ToDate = %v", got)
}

func TestHistoryWindow(t *testing.T) {
	t.Parallel()
	got := HistoryStartYear(local(2027, 6, 15), 2)
	assert.Equal(t, 2025, got, "two years back = %d", got)
	got = HistoryStartYear(local(2027, 6, 15), 0)
	assert.Equal(t, 2027, got, "zero years back = %d", got)
	got = HistoryStartYear(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local), 2)
	assert.Equal(t, 2025, got, "first of January = %d", got)
	assert.Equal(t, "202501", ChargesFrom(2025), "charge window start")
}
