// Package dates holds the calendar and date formatting helpers. "Local" means
// the time zone of the server process.
package dates

import (
	"fmt"
	"time"
)

const (
	daysInWeek = 7
	// Six weeks hold every month, so the calendar keeps its height.
	weeksShown = 6
	monday     = 1
	isoLayout  = "2006-01-02"
)

// Weekday names a day of the week in Polish.
type Weekday struct{ Short, Long string }

// Weekdays lists the days of the week, Monday first.
var Weekdays = []Weekday{
	{"pn", "poniedziałek"}, {"wt", "wtorek"}, {"śr", "środa"}, {"cz", "czwartek"},
	{"pt", "piątek"}, {"sb", "sobota"}, {"nd", "niedziela"},
}

var monthsNominative = [...]string{
	"styczeń", "luty", "marzec", "kwiecień", "maj", "czerwiec",
	"lipiec", "sierpień", "wrzesień", "październik", "listopad", "grudzień",
}

var monthsGenitive = [...]string{
	"stycznia", "lutego", "marca", "kwietnia", "maja", "czerwca",
	"lipca", "sierpnia", "września", "października", "listopada", "grudnia",
}

// ParseISODate reads "YYYY-MM-DD" as a local date; out-of-range parts roll
// over, as time.Date normalizes them.
func ParseISODate(iso string) time.Time {
	var year, month, day int
	_, _ = fmt.Sscanf(iso, "%d-%d-%d", &year, &month, &day)
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local)
}

// AddDays moves an ISO date by a number of days.
func AddDays(iso string, days int) string {
	return ToLocalISODate(ParseISODate(iso).AddDate(0, 0, days))
}

// AddMonths is the same day of another month, or its last day when shorter.
func AddMonths(iso string, months int) string {
	date := ParseISODate(iso)
	target := time.Date(date.Year(), date.Month()+time.Month(months), 1, 0, 0, 0, 0, time.Local)
	lastDay := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
	day := min(date.Day(), lastDay)
	return ToLocalISODate(time.Date(target.Year(), target.Month(), day, 0, 0, 0, 0, time.Local))
}

// MonthWeeks lists the weeks, Monday first, of the month containing the date.
func MonthWeeks(iso string) [][]string {
	date := ParseISODate(iso)
	first := time.Date(date.Year(), date.Month(), 1, 0, 0, 0, 0, time.Local)
	lead := (int(first.Weekday()) - monday + daysInWeek) % daysInWeek
	start := AddDays(ToLocalISODate(first), -lead)

	weeks := make([][]string, weeksShown)
	for week := range weeks {
		weeks[week] = make([]string, daysInWeek)
		for day := range weeks[week] {
			weeks[week][day] = AddDays(start, week*daysInWeek+day)
		}
	}
	return weeks
}

// FormatMonth renders "listopad 2026".
func FormatMonth(iso string) string {
	date := ParseISODate(iso)
	return fmt.Sprintf("%s %d", monthsNominative[date.Month()-1], date.Year())
}

// FormatLongDay renders "27 listopada 2026".
func FormatLongDay(iso string) string {
	return longDay(ParseISODate(iso))
}

func longDay(date time.Time) string {
	return fmt.Sprintf("%d %s %d", date.Day(), monthsGenitive[date.Month()-1], date.Year())
}
