package parse

import (
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

const (
	// numberPattern is a printed number such as "-4,700000"; no thousands
	// separators.
	numberPattern = `(-?\d+(?:,\d+)?)`
	datePattern   = `(\d{2}/\d{2}/\d{4})`
	resultLabel   = `(Nadpłata|Niedopłata|Razem do zapłaty|Do zapłaty)`

	overpaidLabel = "Nadpłata"
	// time.Date maps the years 0 to 99 onto 1900 to 1999, so years below
	// firstFullYear are refused before the round-trip check.
	firstFullYear = 100
	printedParts  = 3
)

// parseNumber reads a number matched by numberPattern.
func parseNumber(value string) decimal.Decimal {
	return decimal.RequireFromString(strings.Replace(value, ",", ".", 1))
}

// parsePrintedDate turns "30/09/2022" into "2022-09-30"; false when it is not
// a calendar date. The value is one matched by datePattern.
func parsePrintedDate(value string) (string, bool) {
	parts := strings.Split(value, "/")
	if len(parts) != printedParts {
		return "", false
	}
	day, errDay := strconv.Atoi(parts[0])
	month, errMonth := strconv.Atoi(parts[1])
	year, errYear := strconv.Atoi(parts[2])
	if errDay != nil || errMonth != nil || errYear != nil || year < firstFullYear {
		return "", false
	}
	iso := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	if iso != parts[2]+"-"+parts[1]+"-"+parts[0] {
		return "", false
	}
	return iso, true
}

// signedResult is a printed result as a signed amount: negative when
// overpaid. An overpaid amount is printed either way ("150,40" or
// "-150,40"), so its magnitude is negated, never the printed sign.
func signedResult(label, value string) decimal.Decimal {
	amount := parseNumber(value)
	if label == overpaidLabel {
		return amount.Abs().Neg()
	}
	return amount
}

func unrecognised(row Row, reason string) settlements.ParseProblem {
	return settlements.ParseProblem{
		Kind:    settlements.ProblemUnrecognised,
		Page:    settlements.IntPtr(row.Page),
		Message: reason + ": „" + row.Text + "”",
	}
}
