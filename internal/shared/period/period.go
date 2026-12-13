// Package period handles "YYYYMM" accounting periods and the history window.
package period

import (
	"fmt"
	"strconv"
	"time"
)

const (
	yearLength      = 4
	length          = 6
	firstMonthIndex = 0
	lastMonthIndex  = 11
	monthsInYear    = 12
)

// FromMonthIndex builds the period of a zero-based month.
func FromMonthIndex(year, monthIndex int) string {
	return fmt.Sprintf("%d%02d", year, monthIndex+1)
}

// Year is the year of a period.
func Year(period string) int {
	year, _ := strconv.Atoi(period[:min(yearLength, len(period))])
	return year
}

// YearStart is January of the year.
func YearStart(year int) string { return FromMonthIndex(year, firstMonthIndex) }

// YearEnd is December of the year.
func YearEnd(year int) string { return FromMonthIndex(year, lastMonthIndex) }

// FromDate is the period of a date in the server's local time zone.
func FromDate(date time.Time) string {
	local := date.Local()
	return FromMonthIndex(local.Year(), int(local.Month())-1)
}

// ToDate is the first day of the period in the server's local time zone.
func ToDate(period string) time.Time {
	year, monthIndex := split(period)
	return time.Date(year, time.Month(monthIndex+1), 1, 0, 0, 0, 0, time.Local)
}

// Between lists every period from start to end inclusively.
func Between(start, end string) []string {
	periods := []string{}
	year, monthIndex := split(start)
	endYear, endMonthIndex := split(end)
	for year < endYear || (year == endYear && monthIndex <= endMonthIndex) {
		periods = append(periods, FromMonthIndex(year, monthIndex))
		monthIndex++
		if monthIndex == monthsInYear {
			year, monthIndex = year+1, 0
		}
	}
	return periods
}

func split(period string) (year, monthIndex int) {
	year = Year(period)
	if len(period) >= length {
		month, _ := strconv.Atoi(period[yearLength:length])
		monthIndex = month - 1
	}
	return year, monthIndex
}

// HistoryStartYear is the first year of tenant history still shown.
func HistoryStartYear(now time.Time, yearsBack int) int {
	return now.Local().Year() - yearsBack
}

// ChargesFrom is the lowest charge period of the window starting in startYear.
func ChargesFrom(startYear int) string { return YearStart(startYear) }
