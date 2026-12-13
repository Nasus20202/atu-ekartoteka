package validate

import (
	"fmt"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

type credit struct {
	description string
	amount      decimal.Decimal
}

type monthLines struct {
	total      decimal.Decimal
	settlement decimal.Decimal
	// Negative lines that are not settlements, summed per description in
	// the order they first appear
	credits []credit
}

func (m *monthLines) addCredit(description string, amount decimal.Decimal) {
	for i := range m.credits {
		if m.credits[i].description == description {
			m.credits[i].amount = m.credits[i].amount.Add(amount)
			return
		}
	}
	m.credits = append(m.credits, credit{description, decimal.Zero.Add(amount)})
}

// Same owner#apartment identity as the importers, plus the YYYYMM period.
func crossFileKey(ownerID, apartmentID, period string) string {
	return dataimport.ApartmentKey(ownerID, apartmentID) + "|" + period
}

// isSettlementLine checks the prefix with strings.ToLower. Unicode
// lowercasing differs only on U+0130 ("i" plus a combining dot instead of
// "i") and the final sigma; neither changes whether a text starts with the
// settlement prefix, which ends in a plain "i".
func isSettlementLine(entry parse.ChargeEntry) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(entry.Description)), dataimport.SettlementDescriptionPrefix)
}

func collectMonthLines(entries []parse.ChargeEntry) map[string]*monthLines {
	months := map[string]*monthLines{}
	for _, entry := range entries {
		key := crossFileKey(entry.ID, entry.ApartmentExternalID, entry.Period)
		month := months[key]
		if month == nil {
			month = &monthLines{}
			months[key] = month
		}
		amount := entry.TotalAmount
		month.total = month.total.Add(amount)
		switch {
		case isSettlementLine(entry):
			month.settlement = month.settlement.Add(amount)
		case amount.IsNegative():
			month.addCredit(strings.TrimSpace(entry.Description), amount)
		}
	}
	return months
}

func formatCredits(credits []credit) string {
	parts := make([]string, len(credits))
	for i, c := range credits {
		parts[i] = c.description + " " + c.amount.StringFixed(2)
	}
	return strings.Join(parts, ", ")
}

func describeGap(difference, unexplained decimal.Decimal, explained bool, credits []credit) string {
	if explained {
		return "(różnica " + difference.StringFixed(2) + " równa wyrównaniom)"
	}
	if !unexplained.IsNegative() || len(credits) == 0 {
		return "(niewyjaśniona różnica " + unexplained.StringFixed(2) + ")"
	}
	return "(niewyjaśniona różnica " + unexplained.StringFixed(2) + "; ujemne pozycje bez wyrównań: " + formatCredits(credits) + ")"
}

// ChargesCrossFile compares the monthly charges of wplaty.txt with the sums of
// the charge lines: one warning per owner, apartment and year listing every
// differing month.
func ChargesCrossFile(charges []parse.ChargeEntry, payments []parse.PaymentEntry) []dataimport.ImportWarning {
	warnings := []dataimport.ImportWarning{}
	months := collectMonthLines(charges)

	for _, payment := range payments {
		differing := []string{}
		totalDifference := decimal.Zero
		explainedBySettlement := 0

		for i, monthlyCharge := range payment.MonthlyCharges {
			period := fmt.Sprintf("%d%02d", payment.Year, i+1)
			lines := months[crossFileKey(payment.ExternalID, payment.ApartmentCode, period)]
			if lines == nil {
				lines = &monthLines{}
			}
			nalSum := lines.total
			if monthlyCharge.IsZero() && nalSum.IsZero() {
				continue
			}
			delta := monthlyCharge.Sub(nalSum).Abs()
			if !delta.GreaterThan(dataimport.CrossChargesTolerance) {
				continue
			}

			difference := nalSum.Sub(monthlyCharge)
			unexplained := difference.Sub(lines.settlement)
			explained := !lines.settlement.IsZero() && unexplained.Abs().LessThanOrEqual(dataimport.CrossChargesTolerance)
			if explained {
				explainedBySettlement++
			}
			differing = append(differing, fmt.Sprintf("%s: suma naliczeń %s ≠ naliczenia z wpłat %s ",
				period, nalSum.StringFixed(2), monthlyCharge.StringFixed(2))+
				describeGap(difference, unexplained, explained, lines.credits))
			totalDifference = totalDifference.Add(delta)
		}

		if len(differing) == 0 {
			continue
		}
		warnings = append(warnings, dataimport.ImportWarning{
			Kind:                dataimport.WarningChargesMismatch,
			ApartmentExternalID: payment.ApartmentCode,
			Year:                ptr(payment.Year),
			Difference:          ptr(totalDifference.StringFixed(4)),
			Months:              &dataimport.MonthCounts{Differing: len(differing), ExplainedBySettlement: explainedBySettlement},
			Message: fmt.Sprintf("Lokal %s (właściciel %s), rok %d: %d mies. z różnicą — %s. ",
				payment.ApartmentCode, payment.ExternalID, payment.Year, len(differing), strings.Join(differing, "; ")) +
				dataimport.MonthlyChargesIgnoredNote,
		})
	}

	return warnings
}
