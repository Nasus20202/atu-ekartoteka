package dates

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	// MaxHours is the last hour of a day.
	MaxHours = 23
	// MaxMinutes is the last minute of an hour.
	MaxMinutes = 59

	appTimeZone      = "Europe/Warsaw"
	emptyOwnerPeriod = "Brak"
	plDateLayout     = "02.01.2006"
)

var (
	appLocation     = mustLoad(appTimeZone)
	dateTimePattern = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})T(\d{2}):(\d{2})$`)
)

func mustLoad(name string) *time.Location {
	location, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return location
}

// AppLocation is the time zone users of the application live in.
func AppLocation() *time.Location { return appLocation }

// ToLocalISODate renders YYYY-MM-DD in the local time zone.
func ToLocalISODate(date time.Time) string {
	return date.Local().Format(isoLayout)
}

// ToLocalDateTimeInput renders YYYY-MM-DDTHH:mm in the local time zone.
func ToLocalDateTimeInput(date time.Time) string {
	return date.Local().Format("2006-01-02T15:04")
}

// FormatDateTime renders "27 listopada 2026 12:30" in the app's time zone.
func FormatDateTime(value time.Time) string {
	local := value.In(appLocation)
	return longDay(local) + " " + local.Format("15:04")
}

// FormatUTCDate renders a calendar date stored at midnight UTC.
func FormatUTCDate(date time.Time) string {
	return date.UTC().Format(plDateLayout)
}

// FormatOwnerPeriod renders "od 01.01.2020 do 31.01.2020", one side or "Brak".
func FormatOwnerPeriod(validFrom, validTo *time.Time) string {
	parts := []string{}
	if validFrom != nil {
		parts = append(parts, "od "+FormatUTCDate(*validFrom))
	}
	if validTo != nil {
		parts = append(parts, "do "+FormatUTCDate(*validTo))
	}
	if len(parts) == 0 {
		return emptyOwnerPeriod
	}
	return strings.Join(parts, " ")
}

// DateTimeParts are the parts of a "YYYY-MM-DDTHH:mm" value.
type DateTimeParts struct {
	Day     string
	Hours   int
	Minutes int
	Time    string
}

// SplitDateTime splits a date picker value; ok is false when it has no parts.
func SplitDateTime(value string) (parts DateTimeParts, ok bool) {
	match := dateTimePattern.FindStringSubmatch(value)
	if match == nil {
		return DateTimeParts{}, false
	}
	hours, _ := strconv.Atoi(match[2])
	minutes, _ := strconv.Atoi(match[3])
	return DateTimeParts{Day: match[1], Hours: hours, Minutes: minutes, Time: match[2] + ":" + match[3]}, true
}

// JoinDateTime joins a day with a time.
func JoinDateTime(day string, hours, minutes int) string {
	return fmt.Sprintf("%sT%02d:%02d", day, hours, minutes)
}

// JoinDateEnd joins a day with its last minute: a deadline chosen by its day
// alone lasts until the end of that day.
func JoinDateEnd(day string) string {
	return JoinDateTime(day, MaxHours, MaxMinutes)
}
