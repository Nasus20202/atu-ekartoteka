package validate

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

func summary(year int, mismatch bool) dataimport.YearBalanceSummary {
	return dataimport.YearBalanceSummary{Year: year, OpeningBalance: "100.00", CalculatedClosing: "100.00", ClosingMismatch: mismatch, Records: []dataimport.YearRecord{}, NewRecordsOpening: "0.00"}
}

func statuses(rows []dataimport.YearBalanceRow) []dataimport.YearStatus {
	result := []dataimport.YearStatus{}
	for _, row := range rows {
		result = append(result, row.Status)
	}
	return result
}

func warningAt(year *int, period *string) dataimport.ImportWarning {
	return dataimport.ImportWarning{Kind: dataimport.WarningChargesMismatch, ApartmentExternalID: "apt-1", Message: "uwaga", Year: year, Period: period}
}

func TestWithYearStatus(t *testing.T) {
	t.Parallel()
	two := []dataimport.YearBalanceSummary{summary(2024, false), summary(2025, false)}
	const ok, warn, fail = dataimport.YearOK, dataimport.YearWarning, dataimport.YearError
	cases := []struct {
		name     string
		rows     []dataimport.YearBalanceSummary
		errors   []dataimport.ImportErrorItem
		warnings []dataimport.ImportWarning
		want     []dataimport.YearStatus
	}{
		{"no issues", two, nil, nil, []dataimport.YearStatus{ok, ok}},
		{"warning year", two, nil, []dataimport.ImportWarning{warningAt(intPtr(2025), nil)}, []dataimport.YearStatus{ok, warn}},
		{"warning period", two, nil, []dataimport.ImportWarning{warningAt(nil, strPtr("202412"))}, []dataimport.YearStatus{warn, ok}},
		{"warning without year", two, nil, []dataimport.ImportWarning{warningAt(nil, nil)}, []dataimport.YearStatus{warn, warn}},
		{"closing mismatch", []dataimport.YearBalanceSummary{summary(2024, true), summary(2025, false), summary(2026, false)}, nil, nil, []dataimport.YearStatus{warn, warn, ok}},
		{"shared error", two, []dataimport.ImportErrorItem{{Kind: dataimport.ErrorBalanceMismatch, Message: "błąd"}}, nil, []dataimport.YearStatus{fail, fail}},
		{"error year", two, []dataimport.ImportErrorItem{{Kind: dataimport.ErrorBalanceMismatch, Message: "błąd 2025", Year: intPtr(2025)}}, nil, []dataimport.YearStatus{ok, fail}},
	}
	for _, c := range cases {
		got := statuses(WithYearStatus(c.rows, c.errors, c.warnings))
		assert.Equal(t, c.want, got, "%s: %v", c.name, got)
	}
	rows := WithYearStatus(two, nil, []dataimport.ImportWarning{warningAt(intPtr(2025), nil)})
	assert.Equal(t, 0, rows[0].IssueCount, "issue counts: %+v", rows)
	assert.Equal(t, 1, rows[1].IssueCount, "issue counts: %+v", rows)
}

// periodToYear reads the first four characters trimmed: " 2021" is year 202, "abcd" none.
func TestWithYearStatusPeriodYear(t *testing.T) {
	t.Parallel()
	rows := []dataimport.YearBalanceSummary{summary(202, false), summary(2024, false)}
	cases := []struct {
		period string
		want   []dataimport.YearStatus
	}{
		{" 2021", []dataimport.YearStatus{dataimport.YearWarning, dataimport.YearOK}},
		{"2024-01", []dataimport.YearStatus{dataimport.YearOK, dataimport.YearWarning}},
		{"abcd", []dataimport.YearStatus{dataimport.YearOK, dataimport.YearOK}},
	}
	for _, c := range cases {
		got := statuses(WithYearStatus(rows, nil, []dataimport.ImportWarning{warningAt(nil, strPtr(c.period))}))
		assert.Equal(t, c.want, got, "%q: %v", c.period, got)
	}
}
