// Package validate checks parsed settlement records against themselves, the
// other selected files and the stored data, which callers pass in.
package validate

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// IssueContext is where a finding belongs. Subject names the record in front
// of every message.
type IssueContext struct {
	FileName            string
	Page                *int
	ApartmentExternalID *string
	Subject             string
}

// WithPage returns the context on another page.
func (c IssueContext) WithPage(page *int) IssueContext {
	c.Page = page
	return c
}

// RecordSubject names a record: "TST01-1, Kowalska Anna, okres 01.05.2022–30.09.2022".
func RecordSubject(apartment string, h settlements.Header) string {
	return apartment + ", " + h.PrintedOwner + ", okres " + settlements.FormatSpan(h.PeriodFrom, h.PeriodTo)
}

func newIssue(severity settlements.Severity, c IssueContext, kind settlements.IssueKind, message string) settlements.Issue {
	return settlements.Issue{
		Kind:                kind,
		Severity:            severity,
		FileName:            c.FileName,
		Page:                c.Page,
		ApartmentExternalID: c.ApartmentExternalID,
		Message:             c.Subject + ": " + message,
	}
}

// ErrorIssue is a finding that blocks the record.
func ErrorIssue(c IssueContext, kind settlements.IssueKind, message string) settlements.Issue {
	return newIssue(settlements.SeverityError, c, kind, message)
}

// WarningIssue is a finding that is reported only.
func WarningIssue(c IssueContext, kind settlements.IssueKind, message string) settlements.Issue {
	return newIssue(settlements.SeverityWarning, c, kind, message)
}

// Column is a kind of database column a value is stored in.
type Column int

// Columns of the settlement tables.
const (
	ColumnAmount Column = iota
	ColumnQuantity
	ColumnReading
	ColumnCoefficient
)

// precision is the decimal places and total digits of the database columns.
var precision = map[Column]struct{ digits, places int }{
	ColumnAmount:      {14, 4},
	ColumnQuantity:    {14, 6},
	ColumnReading:     {14, 3},
	ColumnCoefficient: {7, 4},
}

// CoefficientPlaces is the scale of the coefficient column.
const CoefficientPlaces = 4

// FitsColumn reports whether the database can keep the value exactly as
// printed.
func FitsColumn(value decimal.Decimal, column Column) bool {
	p := precision[column]
	limit := decimal.New(1, int32(p.digits-p.places)) //nolint:gosec // small constants
	return settlements.FractionDigits(value) <= p.places && value.Abs().LessThan(limit)
}

// ColumnValue is a value with the column it goes to.
type ColumnValue struct {
	Value  decimal.Decimal
	Column Column
}

// UnstorableValues lists the values that do not fit their columns.
func UnstorableValues(values []ColumnValue) []decimal.Decimal {
	var out []decimal.Decimal
	for _, v := range values {
		if !FitsColumn(v.Value, v.Column) {
			out = append(out, v.Value)
		}
	}
	return out
}
