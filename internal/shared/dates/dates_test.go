package dates

import (
	"testing"
	"time"
)

func TestMonthWeeks(t *testing.T) {
	weeks := MonthWeeks("2026-11-27")
	if len(weeks) != 6 {
		t.Fatalf("weeks = %d", len(weeks))
	}
	for _, week := range weeks {
		if len(week) != 7 {
			t.Fatalf("week length %d", len(week))
		}
	}
	if weeks[0][0] != "2026-10-26" || weeks[0][6] != "2026-11-01" || weeks[5][6] != "2026-12-06" {
		t.Errorf("layout: %v", weeks)
	}
	if got := MonthWeeks("2026-06-15")[0][0]; got != "2026-06-01" {
		t.Errorf("month starting on Monday: %s", got)
	}
}

func TestAddDaysAndMonths(t *testing.T) {
	cases := []struct{ got, want string }{
		{AddDays("2026-12-31", 1), "2027-01-01"},
		{AddDays("2026-03-01", -1), "2026-02-28"},
		{AddMonths("2026-01-15", 1), "2026-02-15"},
		{AddMonths("2028-01-31", 1), "2028-02-29"},
		{AddMonths("2026-01-31", -2), "2025-11-30"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %s, want %s", c.got, c.want)
		}
	}
}

func TestPolishNames(t *testing.T) {
	if got := FormatMonth("2026-11-27"); got != "listopad 2026" {
		t.Errorf("month: %s", got)
	}
	if got := FormatLongDay("2026-11-27"); got != "27 listopada 2026" {
		t.Errorf("day: %s", got)
	}
}

func TestLocalDate(t *testing.T) {
	at := func(y int, m time.Month, d, h, minute int) time.Time {
		return time.Date(y, m, d, h, minute, 0, 0, time.Local)
	}
	cases := []struct{ got, want string }{
		{ToLocalISODate(at(2026, 11, 1, 0, 30)), "2026-11-01"},
		{ToLocalISODate(at(2026, 1, 9, 23, 59)), "2026-01-09"},
		{ToLocalDateTimeInput(at(2026, 11, 1, 7, 5)), "2026-11-01T07:05"},
		{ToLocalDateTimeInput(at(2026, 12, 31, 23, 59)), "2026-12-31T23:59"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %s, want %s", c.got, c.want)
		}
	}
}

func TestFormatDateTime(t *testing.T) {
	cases := map[string]string{
		"2026-11-27T11:30:00Z": "27 listopada 2026 12:30",
		"2026-07-01T10:00:00Z": "1 lipca 2026 12:00",
		"2026-07-01T06:05:00Z": "1 lipca 2026 08:05",
	}
	for in, want := range cases {
		value, _ := time.Parse(time.RFC3339, in)
		if got := FormatDateTime(value); got != want {
			t.Errorf("FormatDateTime(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestFormatOwnerPeriod(t *testing.T) {
	from := time.Date(2020, 1, 1, 12, 0, 0, 0, time.UTC)
	to := time.Date(2020, 1, 31, 12, 0, 0, 0, time.UTC)
	next := time.Date(2020, 2, 1, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		from, to *time.Time
		want     string
	}{
		{&from, &to, "od 01.01.2020 do 31.01.2020"},
		{&next, nil, "od 01.02.2020"},
		{nil, &to, "do 31.01.2020"},
		{nil, nil, "Brak"},
	}
	for _, c := range cases {
		if got := FormatOwnerPeriod(c.from, c.to); got != c.want {
			t.Errorf("got %q, want %q", got, c.want)
		}
	}
}

func TestDateTimeValue(t *testing.T) {
	parts, ok := SplitDateTime("2026-12-31T08:05")
	want := DateTimeParts{Day: "2026-12-31", Hours: 8, Minutes: 5, Time: "08:05"}
	if !ok || parts != want {
		t.Errorf("split = %+v %v", parts, ok)
	}
	for _, value := range []string{"", "2026-12-31", "soon"} {
		if _, ok := SplitDateTime(value); ok {
			t.Errorf("%q has parts", value)
		}
	}
	if got := JoinDateTime("2026-12-31", 8, 5); got != "2026-12-31T08:05" {
		t.Errorf("join: %s", got)
	}
	if got := JoinDateEnd("2026-12-31"); got != "2026-12-31T23:59" {
		t.Errorf("join end: %s", got)
	}
}

func TestAppLocation(t *testing.T) {
	if got := AppLocation(); got == nil || got.String() != "Europe/Warsaw" {
		t.Errorf("location = %v", got)
	}
	first, second := AppLocation(), AppLocation()
	if first != second {
		t.Error("location must be the same instance")
	}
}
