package validate

import (
	"strconv"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

const periodYearLength = 4

// periodToYear reads the year a period starts with; ok is false when it
// does not start with a number, in which case it matches no year.
func periodToYear(period string) (int, bool) {
	runes := []rune(period)
	year, err := strconv.Atoi(strings.TrimSpace(string(runes[:min(periodYearLength, len(runes))])))
	return year, err == nil
}

// warningAppliesToYear reports whether a warning counts against the given
// year: a warning without a year applies to every year, one with a period
// that does not start with a year applies to none.
func warningAppliesToYear(warning dataimport.ImportWarning, year int) bool {
	if warning.Year != nil {
		return *warning.Year == year
	}
	if warning.Period != nil && *warning.Period != "" {
		periodYear, ok := periodToYear(*warning.Period)
		return ok && periodYear == year
	}
	return true
}

// WithYearStatus marks each year as ok, warning or error. An error without a
// year marks every year; an error with a year marks that year. A warning
// without a year applies to every year. A closing mismatch counts against the
// year it closes and the year it opens.
func WithYearStatus(rows []dataimport.YearBalanceSummary, errors []dataimport.ImportErrorItem, warnings []dataimport.ImportWarning) []dataimport.YearBalanceRow {
	sharedError := false
	errorYears := map[int]bool{}
	for _, err := range errors {
		if err.Year == nil {
			sharedError = true
		} else {
			errorYears[*err.Year] = true
		}
	}

	result := make([]dataimport.YearBalanceRow, 0, len(rows))
	previousMismatch := false
	for _, row := range rows {
		issueCount := 0
		for _, warning := range warnings {
			if warningAppliesToYear(warning, row.Year) {
				issueCount++
			}
		}
		if row.ClosingMismatch {
			issueCount++
		}
		if previousMismatch {
			issueCount++
		}
		previousMismatch = row.ClosingMismatch

		status := dataimport.YearOK
		switch {
		case sharedError || errorYears[row.Year]:
			status = dataimport.YearError
		case issueCount > 0:
			status = dataimport.YearWarning
		}
		result = append(result, dataimport.YearBalanceRow{
			Year: row.Year, OpeningBalance: row.OpeningBalance, CalculatedClosing: row.CalculatedClosing,
			ClosingMismatch: row.ClosingMismatch, IssueCount: issueCount, Status: status,
			Records: row.Records, NewRecordsOpening: row.NewRecordsOpening,
		})
	}
	return result
}
