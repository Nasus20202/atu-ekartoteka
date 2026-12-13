package admin

import (
	"regexp"
	"strconv"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

const (
	periodYearLength = 4
	periodLength     = 6
	twoDigitYear     = 100
	baseYear         = 1900
)

var digits = regexp.MustCompile(`^[0-9]+$`)

// IsoOrNull is a timestamp as an ISO string, or nil when there is none.
func IsoOrNull(date *time.Time) *string {
	if date == nil {
		return nil
	}
	formatted := isotime.Format(*date)
	return &formatted
}

// PeriodToIsoMonth is a "YYYYMM" charge period as the first day of that month (UTC), ISO string.
// Anything but six digits gives nil.
func PeriodToIsoMonth(period *string) *string {
	if period == nil || len(*period) != periodLength || !digits.MatchString(*period) {
		return nil
	}
	year, _ := strconv.Atoi((*period)[:periodYearLength])
	month, _ := strconv.Atoi((*period)[periodYearLength:])
	if year < twoDigitYear {
		// Date.UTC reads the years 0-99 as 1900-1999.
		year += baseYear
	}
	formatted := isotime.Format(time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC))
	return &formatted
}
