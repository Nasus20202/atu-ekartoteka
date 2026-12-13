package period

import (
	"reflect"
	"testing"
	"time"
)

func local(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 12, 0, 0, 0, time.Local)
}

func TestFromDate(t *testing.T) {
	cases := []struct {
		in   time.Time
		want string
	}{
		{local(2026, 5, 31), "202605"},
		{local(2026, 1, 15), "202601"},
		{local(2025, 12, 1), "202512"},
	}
	for _, c := range cases {
		if got := FromDate(c.in); got != c.want {
			t.Errorf("FromDate(%v) = %s, want %s", c.in, got, c.want)
		}
	}
}

func TestFromMonthIndex(t *testing.T) {
	if FromMonthIndex(2026, 0) != "202601" || FromMonthIndex(2026, 11) != "202612" {
		t.Fatal("zero-based month index")
	}
	if FromMonthIndex(0, 0) != "001" {
		t.Fatalf("year 0 = %s", FromMonthIndex(0, 0))
	}
}

func TestBetween(t *testing.T) {
	cases := []struct {
		start, end string
		want       []string
	}{
		{"202511", "202602", []string{"202511", "202512", "202601", "202602"}},
		{"202605", "202605", []string{"202605"}},
		{"202606", "202605", []string{}},
	}
	for _, c := range cases {
		if got := Between(c.start, c.end); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Between(%s, %s) = %v", c.start, c.end, got)
		}
	}
}

func TestYearHelpers(t *testing.T) {
	if Year("202605") != 2026 || YearStart(2025) != "202501" || YearEnd(2025) != "202512" {
		t.Fatal("year helpers")
	}
	if got := ToDate("202605"); got.Year() != 2026 || got.Month() != 5 || got.Day() != 1 {
		t.Fatalf("ToDate = %v", got)
	}
}

func TestHistoryWindow(t *testing.T) {
	if got := HistoryStartYear(local(2027, 6, 15), 2); got != 2025 {
		t.Errorf("two years back = %d", got)
	}
	if got := HistoryStartYear(local(2027, 6, 15), 0); got != 2027 {
		t.Errorf("zero years back = %d", got)
	}
	if got := HistoryStartYear(time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local), 2); got != 2025 {
		t.Errorf("first of January = %d", got)
	}
	if ChargesFrom(2025) != "202501" {
		t.Error("charge window start")
	}
}
