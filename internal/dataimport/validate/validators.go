// Package validate holds the checks of the legacy import: line totals,
// payment balances, charges against payments, opening balances across years,
// skipped records and the yearly balance overview.
package validate

import (
	"fmt"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

func ptr[T any](value T) *T { return &value }

// NalCzynsz warns about charge lines whose total is not quantity × unit price.
func NalCzynsz(entries []parse.ChargeEntry) []dataimport.ImportWarning {
	warnings := []dataimport.ImportWarning{}

	for _, entry := range entries {
		expected := entry.Quantity.Mul(entry.UnitPrice)
		delta := entry.TotalAmount.Sub(expected).Abs()
		if !delta.GreaterThan(dataimport.NalAmountTolerance) {
			continue
		}
		warnings = append(warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningLineTotal,
			ApartmentExternalID: entry.ApartmentExternalID,
			Period:              ptr(entry.Period),
			LineNo:              ptr(entry.LineNo),
			Difference:          ptr(delta.StringFixed(4)),
			Message: fmt.Sprintf("Naliczenie %s (lokal %s, linia %d): suma %s ≠ %s × %s = %s (różnica %s)",
				entry.ID, entry.ApartmentExternalID, entry.LineNo,
				entry.TotalAmount.StringFixed(4), entry.Quantity.StringFixed(4), entry.UnitPrice.StringFixed(4),
				expected.StringFixed(4), delta.StringFixed(4)),
		})
	}

	return warnings
}

type paymentIdentity struct {
	openingBalance, closingBalance, totalPayments, totalCharges, computed, delta decimal.Decimal
	mismatch                                                                     bool
}

func checkPaymentIdentity(entry parse.PaymentEntry) paymentIdentity {
	check := paymentIdentity{
		openingBalance: entry.OpeningBalance,
		closingBalance: entry.ClosingBalance,
		totalPayments:  dataimport.SumDecimals(entry.MonthlyPayments),
		totalCharges:   dataimport.SumDecimals(entry.MonthlyCharges),
	}
	check.computed = check.openingBalance.Add(check.totalPayments).Sub(check.totalCharges)
	check.delta = check.closingBalance.Sub(check.computed).Abs()
	check.mismatch = check.delta.GreaterThan(dataimport.WplatyBalanceTolerance)
	return check
}

// Wplaty reports payment rows whose closing balance is not opening balance +
// payments - charges; each one blocks the import of the HOA.
func Wplaty(entries []parse.PaymentEntry) []dataimport.ImportErrorItem {
	errors := []dataimport.ImportErrorItem{}

	for _, entry := range entries {
		check := checkPaymentIdentity(entry)
		if !check.mismatch {
			continue
		}
		errors = append(errors, dataimport.ImportErrorItem{
			Kind: dataimport.ErrorBalanceMismatch,
			Year: ptr(entry.Year),
			Message: fmt.Sprintf("Wpłata %s (lokal %s, rok %d): saldo zamknięcia %s ≠ %s + %s - %s = %s (różnica %s)",
				entry.ExternalID, entry.ApartmentCode, entry.Year,
				check.closingBalance.StringFixed(4), check.openingBalance.StringFixed(4),
				check.totalPayments.StringFixed(2), check.totalCharges.StringFixed(2), check.computed.StringFixed(2),
				check.delta.StringFixed(4)),
		})
	}

	return errors
}
