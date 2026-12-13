package validate

import (
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func money(value decimal.Decimal) string { return settlements.FormatCurrency(value) }

func within(actual, expected decimal.Decimal) bool {
	return settlements.IsWithinTolerance(actual, expected, settlements.AmountTolerance)
}

func roundingWarnings(r *settlements.ParsedUtilityRecord, c IssueContext) []settlements.Issue {
	issues := []settlements.Issue{}
	for _, l := range r.Lines {
		if !within(l.Quantity.Mul(l.UnitPrice), l.Amount) {
			issues = append(issues, WarningIssue(c.WithPage(nil), settlements.IssueRounding,
				"„"+l.Description+"”: "+q(l.Quantity)+" × "+money(l.UnitPrice)+" to nie "+money(l.Amount)+"."))
		}
	}
	for _, p := range r.PageTotals {
		if !within(p.Total, p.SummarySum) {
			issues = append(issues, WarningIssue(c.WithPage(settlements.IntPtr(p.Page)), settlements.IssueRounding,
				"suma "+money(p.Total)+" różni się od sumy podsumowania "+money(p.SummarySum)+"."))
		}
	}
	return issues
}

// CheckUtilityWarnings reports findings that do not block the import.
func CheckUtilityWarnings(r *settlements.ParsedUtilityRecord, c IssueContext) []settlements.Issue {
	codes := distinct(summaryCodes(r))
	issues := roundingWarnings(r, c)

	var ungrouped []string
	for _, l := range r.Lines {
		if _, ok := settlements.GroupByCode(l.Description, codes); !ok {
			ungrouped = append(ungrouped, "„"+l.Description+"”")
		}
	}
	if len(ungrouped) > 0 {
		return append(issues, WarningIssue(c, settlements.IssueUngrouped,
			"nie można przypisać pozycji "+strings.Join(distinct(ungrouped), ", ")+" do medium. Pominięto porównania ilości i kwot z podsumowaniem, licznikami i naliczeniami."))
	}

	for _, code := range codes {
		consumption, advance, billed, stated := decimal.Zero, decimal.Zero, decimal.Zero, decimal.Zero
		for _, l := range r.Lines {
			if !settlements.InGroup(l.Description, codes, code) {
				continue
			}
			switch l.Kind {
			case settlements.LineConsumption:
				consumption = consumption.Add(l.Amount)
				billed = billed.Add(l.Quantity)
			case settlements.LineAdvance:
				advance = advance.Add(l.Amount)
			}
		}
		for _, s := range r.Summaries {
			if s.Code == code {
				stated = stated.Add(s.Amount)
			}
		}
		if calculated := consumption.Sub(advance); !within(calculated, stated) {
			issues = append(issues, WarningIssue(c, settlements.IssueRounding,
				code+": kwota rozliczenia "+money(stated)+" różni się od różnicy pozycji "+money(calculated)+"."))
		}

		metered := decimal.Zero
		var units []string
		meters := 0
		for _, m := range r.Readings {
			if settlements.InGroup(m.Device, codes, code) {
				meters++
				metered = metered.Add(m.Consumption)
				units = append(units, m.Unit)
			}
		}
		if meters > 0 && !billed.Equal(metered) {
			issues = append(issues, WarningIssue(c, settlements.IssueMeterBilled,
				code+": rozliczone zużycie "+q(billed)+", zużycie według liczników "+q(metered)+"."))
		}
		if units = distinct(units); len(units) > 1 {
			issues = append(issues, WarningIssue(c, settlements.IssueMeterBilled,
				code+": liczniki w różnych jednostkach ("+strings.Join(units, ", ")+")."))
		}
	}
	return issues
}
