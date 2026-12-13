package validate

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

const (
	// Stored dates may shift by the server time zone offset; partial exports end by 30 November.
	yearEndTolerance = 24 * time.Hour
)

// FullYearEndThreshold is the earliest period end that still counts as
// covering the whole year.
func FullYearEndThreshold(year int) time.Time {
	return time.Date(year, time.December, 31, 0, 0, 0, 0, time.Local).Add(-yearEndTolerance)
}

// CoversFullYear reports a period that ends at the end of the year.
func CoversFullYear(dateTo time.Time, year int) bool {
	return !dateTo.Before(FullYearEndThreshold(year))
}

// YearEntry is the part of a payment row the year checks read.
type YearEntry struct {
	ExternalID     string
	ApartmentCode  string
	Year           int
	OpeningBalance decimal.Decimal
}

// PaymentKey is a stored payment row: an apartment and a year.
type PaymentKey struct {
	ApartmentID string
	Year        int
}

// StoredYearEnd is what the cross-year check reads from a stored payment row.
type StoredYearEnd struct {
	LegacyClosingBalance decimal.Decimal
	DateTo               time.Time
}

// PreviousYearKeys lists the stored payment rows the cross-year check needs:
// the previous year of every entry whose apartment was imported. The store
// loads them in one query.
func PreviousYearKeys(apartmentMap map[string]string, entries []YearEntry) []PaymentKey {
	keys := []PaymentKey{}
	for _, entry := range entries {
		if id, ok := apartmentMap[dataimport.ApartmentKey(entry.ExternalID, entry.ApartmentCode)]; ok {
			keys = append(keys, PaymentKey{ApartmentID: id, Year: entry.Year - 1})
		}
	}
	return keys
}

// CrossYearBalances warns when the opening balance of a year differs from the
// closing balance stored from the files for the previous, complete year.
// stored holds the rows PreviousYearKeys asked for that exist. The imported
// closing balances of closed years are unreliable, so this never blocks.
func CrossYearBalances(apartmentMap map[string]string, entries []YearEntry, stored map[PaymentKey]StoredYearEnd) []dataimport.ImportWarning {
	warnings := []dataimport.ImportWarning{}
	for _, entry := range entries {
		prevYear := entry.Year - 1
		apartmentID, ok := apartmentMap[dataimport.ApartmentKey(entry.ExternalID, entry.ApartmentCode)]
		if !ok || apartmentID == "" {
			continue
		}
		prev, ok := stored[PaymentKey{ApartmentID: apartmentID, Year: prevYear}]
		// A partial previous year has no year-end balance to compare against
		if !ok || !CoversFullYear(prev.DateTo, prevYear) {
			continue
		}
		difference := entry.OpeningBalance.Sub(prev.LegacyClosingBalance)
		if !difference.Abs().GreaterThan(dataimport.WplatyBalanceTolerance) {
			continue
		}
		warnings = append(warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningOpeningBalanceFile,
			ApartmentExternalID: entry.ApartmentCode,
			Year:                ptr(entry.Year),
			Difference:          ptr(difference.Abs().StringFixed(4)),
			Message: fmt.Sprintf("Lokal %s, rok %d: saldo otwarcia %s ≠ saldo zamknięcia roku %d z pliku %s. ",
				entry.ApartmentCode, entry.Year, entry.OpeningBalance, prevYear, prev.LegacyClosingBalance) +
				dataimport.ClosingBalanceIgnoredNote,
		})
	}
	return warnings
}
