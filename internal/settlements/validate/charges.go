package validate

import (
	"slices"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// CheckUtilityCharges compares a record with the stored charges of the
// apartment in its months: the settlement repeats what was charged, the
// advances and the difference booked under the names of its consumption
// lines.
func CheckUtilityCharges(r *settlements.ParsedUtilityRecord, charges []settlements.ChargeRow, c IssueContext) []settlements.Issue {
	codes := distinct(summaryCodes(r))
	// Reported as a warning with the other findings of the file
	if !allGrouped(lineNames(r), codes) {
		return []settlements.Issue{}
	}

	charged := map[string]bool{}
	for _, ch := range charges {
		charged[ch.Period] = true
	}
	var missing []string
	for _, month := range settlements.MonthsBetween(r.PeriodFrom, r.PeriodTo) {
		if !charged[month] {
			missing = append(missing, settlements.FormatPeriod(month))
		}
	}
	if len(missing) > 0 {
		return []settlements.Issue{WarningIssue(c, settlements.IssueNotVerified,
			"nie zweryfikowano z naliczeniami, brak naliczeń za: "+strings.Join(missing, ", ")+".")}
	}

	var regular []settlements.ChargeRow
	for _, ch := range charges {
		if !settlements.IsAllocationShaped(ch) {
			regular = append(regular, ch)
		}
	}

	issues := []settlements.Issue{}
	for _, code := range codes {
		chargesOf := func(kind settlements.LineKind) []settlements.ChargeRow {
			names := map[string]bool{}
			for _, l := range r.Lines {
				if l.Kind == kind && settlements.InGroup(l.Description, codes, code) {
					names[settlements.ComparableText(l.Description)] = true
				}
			}
			var out []settlements.ChargeRow
			for _, ch := range regular {
				if names[settlements.ComparableText(ch.Description)] {
					out = append(out, ch)
				}
			}
			return out
		}
		advances, difference, amount := decimal.Zero, decimal.Zero, decimal.Zero
		for _, ch := range chargesOf(settlements.LineAdvance) {
			advances = advances.Add(ch.Quantity)
		}
		for _, ch := range chargesOf(settlements.LineConsumption) {
			difference = difference.Add(ch.Quantity)
			amount = amount.Add(ch.TotalAmount)
		}
		statedAdvances, statedDifference, statedAmount := decimal.Zero, decimal.Zero, decimal.Zero
		for _, s := range r.Summaries {
			if s.Code == code {
				statedAdvances = statedAdvances.Add(s.AdvanceQuantity)
				statedDifference = statedDifference.Add(s.Difference)
				statedAmount = statedAmount.Add(s.Amount)
			}
		}
		var messages []string
		if !advances.Equal(statedAdvances) {
			messages = append(messages, "ilość zaliczek w pliku "+q(statedAdvances)+", w naliczeniach "+q(advances)+".")
		}
		if !difference.Equal(statedDifference) {
			messages = append(messages, "różnica ilości w pliku "+q(statedDifference)+", w naliczeniach "+q(difference)+".")
		}
		if !within(amount, statedAmount) {
			messages = append(messages, "kwota rozliczenia w pliku "+money(statedAmount)+", w naliczeniach "+money(amount)+".")
		}
		for _, m := range messages {
			issues = append(issues, ErrorIssue(c, settlements.IssueCharges, code+": "+m))
		}
	}
	return issues
}

// findAllocation is the December allocation of the apartment that books the
// item's amount: the closest one within the tolerance, the first of equals.
// There may be none, e.g. when the amount was set off against an
// overpayment.
func findAllocation(item settlements.AnnualItem, charges []settlements.ChargeRow) int {
	period := settlements.AllocationPeriod(item.PeriodTo)
	basis := settlements.ComparableText(item.BasisDescription)
	var candidates []int
	for i, ch := range charges {
		if ch.Period == period && ch.UnitPrice.Equal(one) && settlements.ComparableText(ch.Description) == basis &&
			within(ch.TotalAmount, item.Amount) {
			candidates = append(candidates, i)
		}
	}
	if len(candidates) == 0 {
		return -1
	}
	distance := func(i int) decimal.Decimal { return charges[i].TotalAmount.Sub(item.Amount).Abs() }
	slices.SortStableFunc(candidates, func(a, b int) int { return distance(a).Cmp(distance(b)) })
	return candidates[0]
}
