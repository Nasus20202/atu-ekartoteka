package pipeline

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
)

// DriftTarget is a payment entry whose apartment was imported.
type DriftTarget struct {
	Entry       validate.YearEntry
	ApartmentID string
}

// PreviousYearQuery is one condition of the drift query: the stored payment
// of the apartment for the year, if its period ends on or after DateToFrom.
type PreviousYearQuery struct {
	ApartmentID string
	Year        int
	DateToFrom  time.Time
}

// PreviousPayment is a stored payment row the drift check reads.
type PreviousPayment struct {
	ApartmentID     string
	Year            int
	OpeningBalance  decimal.Decimal
	MonthlyPayments [12]decimal.Decimal
}

// DriftTargets lists the entries the drift check covers and the stored rows
// it needs. With no targets the store skips both queries.
func DriftTargets(apartmentMap map[string]string, entries []validate.YearEntry) ([]DriftTarget, []PreviousYearQuery) {
	targets := []DriftTarget{}
	queries := []PreviousYearQuery{}
	for _, entry := range entries {
		id, ok := apartmentMap[dataimport.ApartmentKey(entry.ExternalID, entry.ApartmentCode)]
		if !ok || id == "" {
			continue
		}
		targets = append(targets, DriftTarget{Entry: entry, ApartmentID: id})
		queries = append(queries, PreviousYearQuery{ApartmentID: id, Year: entry.Year - 1, DateToFrom: validate.FullYearEndThreshold(entry.Year - 1)})
	}
	return targets, queries
}

// ChargeSumsRange is the period range of the charge sums the drift check
// needs for the loaded rows; ok is false when there are none, and the store
// then skips the charge query.
func ChargeSumsRange(previous []PreviousPayment) (from, to string, ok bool) {
	if len(previous) == 0 {
		return "", "", false
	}
	low, high := previous[0].Year, previous[0].Year
	for _, payment := range previous {
		low, high = min(low, payment.Year), max(high, payment.Year)
	}
	return fmt.Sprintf("%d01", low), fmt.Sprintf("%d12", high), true
}

// BalanceDriftWarnings warns when the opening balance of a year differs from
// the closing balance derived from charge records for the previous, complete
// year. previous holds the rows the queries returned; sums the charge sums of
// their apartments.
func BalanceDriftWarnings(targets []DriftTarget, previous []PreviousPayment, sums validate.MonthlyChargeSums) []dataimport.ImportWarning {
	warnings := []dataimport.ImportWarning{}
	for _, target := range targets {
		entry := target.Entry
		var prev *PreviousPayment
		for i := range previous {
			if previous[i].ApartmentID == target.ApartmentID && previous[i].Year == entry.Year-1 {
				prev = &previous[i]
				break
			}
		}
		if prev == nil {
			continue
		}
		closing := validate.CalculatedClosingBalance(prev.Year, prev.OpeningBalance, prev.MonthlyPayments, sums[target.ApartmentID])
		difference := entry.OpeningBalance.Sub(closing)
		if !difference.Abs().GreaterThan(dataimport.WplatyBalanceTolerance) {
			continue
		}
		year, diff := entry.Year, difference.Abs().StringFixed(4)
		warnings = append(warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningOpeningBalanceCalculated,
			ApartmentExternalID: entry.ApartmentCode,
			Year:                &year,
			Difference:          &diff,
			Message: fmt.Sprintf("Lokal %s (właściciel %s), rok %d: saldo otwarcia %s ≠ saldo zamknięcia roku %d wyliczone z naliczeń %s",
				entry.ApartmentCode, entry.ExternalID, entry.Year, entry.OpeningBalance.StringFixed(2), prev.Year, closing.StringFixed(2)),
		})
	}
	return warnings
}
