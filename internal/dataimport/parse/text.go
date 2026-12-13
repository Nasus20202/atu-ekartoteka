// Package parse reads the legacy HOA exports (lok, nal_czynsz, pow_czynsz,
// wplaty and WMB dates), which are ISO-8859-2 text with "#"-separated fields.
package parse

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "time/tzdata" // embedded tz database for the Warsaw calendar dates in legacy exports

	"github.com/shopspring/decimal"
	"golang.org/x/text/encoding/charmap"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

const (
	fieldSeparator = "#"
	dateSeparator  = "/"
)

// Decode reads ISO-8859-2 bytes. A UTF-8 BOM is not stripped.
func Decode(content []byte) string {
	decoded, err := charmap.ISO8859_2.NewDecoder().String(string(content))
	if err != nil {
		return string(content)
	}
	return decoded
}

// SplitLines splits on CRLF, CR or LF: legacy exports use all three.
func SplitLines(content string) []string {
	lines := []string{}
	start := 0
	for i := 0; i < len(content); i++ {
		switch content[i] {
		case '\r':
			lines = append(lines, content[start:i])
			if i+1 < len(content) && content[i+1] == '\n' {
				i++
			}
			start = i + 1
		case '\n':
			lines = append(lines, content[start:i])
			start = i + 1
		}
	}
	return append(lines, content[start:])
}

// nonBlankLines drops the lines that are empty after trimming.
func nonBlankLines(content string) []string {
	lines := []string{}
	for _, line := range SplitLines(content) {
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func trimAll(fields []string) []string {
	trimmed := make([]string, len(fields))
	for i, field := range fields {
		trimmed[i] = strings.TrimSpace(field)
	}
	return trimmed
}

const dateLayout = "2/1/2006"

// warsaw is the time zone of the associations whose exports are read; the
// embedded tzdata keeps it available in the distroless image.
var warsaw = loadWarsaw()

func loadWarsaw() *time.Location {
	location, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		return time.Local
	}
	return location
}

// Date reads a "DD/MM/YYYY" date in Europe/Warsaw; nil when the value is
// not a real calendar date in that layout (two-digit years and rolled-over
// days such as 31/02 are rejected).
func Date(value string) *isotime.Time {
	parsed, err := time.ParseInLocation(dateLayout, strings.TrimSpace(value), warsaw)
	if err != nil {
		return nil
	}
	date := isotime.Time(parsed)
	return &date
}

// DecimalValue reads an amount, with the first comma as the decimal
// separator. An unreadable amount is a *dataimport.DecimalError.
func DecimalValue(value string) (decimal.Decimal, error) {
	return dataimport.ParseDecimal(strings.Replace(value, ",", ".", 1))
}

var yyyymmdd = regexp.MustCompile(`^(\d{4})(\d{2})(\d{2})$`)

const minFourDigitYear = 100

// Yyyymmdd reads "YYYYMMDD" as midnight UTC; nil unless it is a real
// calendar date. Years below 100 are rejected, as Date.UTC moved them to 19xx.
func Yyyymmdd(value string) *time.Time {
	match := yyyymmdd.FindStringSubmatch(strings.TrimSpace(value))
	if match == nil {
		return nil
	}
	year, _ := strconv.Atoi(match[1])
	month, _ := strconv.Atoi(match[2])
	day, _ := strconv.Atoi(match[3])
	date := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC)
	if year < minFourDigitYear || date.Year() != year || int(date.Month()) != month || date.Day() != day {
		return nil
	}
	return &date
}

// WmbDate reads the date of a WMB file.
func WmbDate(content []byte) *time.Time {
	return Yyyymmdd(Decode(content))
}
