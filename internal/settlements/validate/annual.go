package validate

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

var one = decimal.NewFromInt(1)

// CheckAnnualCharges compares one item with the apartment's charges and the
// community's charges of the year.
func CheckAnnualCharges(item settlements.AnnualItem, charges []settlements.ChargeRow, community []settlements.CommunityCharges, itemContext IssueContext) []settlements.Issue {
	c := itemContext.WithPage(settlements.IntPtr(item.Page))
	label := "„" + item.BasisDescription + "”"
	basis := settlements.ComparableText(item.BasisDescription)
	allocated := false
	for _, cc := range community {
		allocated = allocated || (cc.Allocated && settlements.ComparableText(cc.Description) == basis)
	}
	if !allocated {
		return []settlements.Issue{WarningIssue(c, settlements.IssueNotVerified,
			label+": nie zweryfikowano, brak naliczeń rozliczeniowych wspólnoty za "+settlements.FormatPeriod(settlements.AllocationPeriod(item.PeriodTo))+".")}
	}

	issues := []settlements.Issue{}
	allocation := findAllocation(item, charges)
	names := settlements.BasisChargeNames(item.BasisDescription)
	months := map[string]bool{}
	for _, m := range settlements.MonthsBetween(item.PeriodFrom, item.PeriodTo) {
		months[m] = true
	}
	flat := decimal.Zero
	for i, ch := range charges {
		if i != allocation && months[ch.Period] && names[settlements.ComparableText(ch.Description)] {
			flat = flat.Add(ch.TotalAmount)
		}
	}
	if !within(flat, item.FlatBasis) {
		issues = append(issues, ErrorIssue(c, settlements.IssueCharges,
			label+": podstawa lokalu w pliku "+money(item.FlatBasis)+", w naliczeniach "+money(flat)+"."))
	}

	total := decimal.Zero
	for _, cc := range community {
		if names[settlements.ComparableText(cc.Description)] {
			total = total.Add(cc.Total)
		}
	}
	stated := item.CommunityBasis.Add(item.CommunityAmount)
	if !settlements.IsWithinTolerance(total, stated, settlements.CrossChargesTolerance) {
		issues = append(issues, WarningIssue(c, settlements.IssueCommunity,
			label+": podstawa i kwota wspólnoty razem "+money(stated)+", w naliczeniach wspólnoty "+money(total)+"."))
	}
	return issues
}

func itemWarnings(item settlements.AnnualItem, context IssueContext) []settlements.Issue {
	warn := func(message string) settlements.Issue {
		return WarningIssue(context.WithPage(settlements.IntPtr(item.Page)), settlements.IssueRounding, "„"+item.BasisDescription+"”: "+message)
	}
	if item.CommunityBasis.IsZero() {
		return []settlements.Issue{warn("nie można sprawdzić wyliczenia, podstawa wspólnoty to 0.")}
	}
	var issues []settlements.Issue
	expected := settlements.Divide(item.CommunityAmount.Mul(item.FlatBasis), item.CommunityBasis)
	if !within(item.Amount, expected) {
		issues = append(issues, warn("kwota "+money(item.Amount)+" różni się od wyliczonej "+money(expected)+"."))
	}
	coefficient := settlements.Divide(item.FlatBasis, item.CommunityBasis).Round(CoefficientPlaces)
	if !coefficient.Equal(item.Coefficient) {
		issues = append(issues, warn("współczynnik "+q(item.Coefficient)+" różni się od wyliczonego "+q(coefficient)+"."))
	}
	return issues
}

// CheckAnnualRecord checks one record against its own printed figures.
func CheckAnnualRecord(r *settlements.ParsedAnnualRecord, c IssueContext) []settlements.Issue {
	seen := map[string]bool{}
	issues := []settlements.Issue{}
	for _, item := range r.Items {
		on := c.WithPage(settlements.IntPtr(item.Page))
		key := settlements.JSONArray(settlements.JSONString(item.Title), settlements.JSONString(item.BasisDescription),
			settlements.JSONString(item.PeriodFrom), settlements.JSONString(item.PeriodTo))
		if seen[key] {
			issues = append(issues, ErrorIssue(on, settlements.IssueInconsistent, "pozycja „"+item.Title+"” występuje dwa razy."))
		}
		seen[key] = true

		storable := FitsColumn(item.Coefficient, ColumnCoefficient)
		for _, v := range []decimal.Decimal{item.CommunityAmount, item.FlatBasis, item.CommunityBasis, item.Amount} {
			storable = storable && FitsColumn(v, ColumnAmount)
		}
		if !storable {
			issues = append(issues, ErrorIssue(on, settlements.IssueUnstorable,
				"pozycja „"+item.Title+"” ma wartości dokładniejsze lub większe, niż można zapisać."))
		}
		issues = append(issues, itemWarnings(item, c)...)
	}
	for _, t := range r.ApartmentTotals {
		if !within(t.Total, t.ItemSum) {
			issues = append(issues, WarningIssue(c.WithPage(settlements.IntPtr(t.Page)), settlements.IssueRounding,
				"suma lokalu "+money(t.Total)+" różni się od sumy pozycji "+money(t.ItemSum)+"."))
		}
	}
	return issues
}

// CheckOwnerTotals reports owner totals that do not add up from the owner's
// apartment totals.
func CheckOwnerTotals(totals []settlements.AnnualOwnerTotal, fileName string) []settlements.Issue {
	issues := []settlements.Issue{}
	for _, t := range totals {
		if !within(t.Total, t.ApartmentSum) {
			issues = append(issues, ErrorIssue(IssueContext{FileName: fileName, Page: settlements.IntPtr(t.Page), Subject: t.PrintedOwner},
				settlements.IssueInconsistent, "suma właściciela "+money(t.Total)+" różni się od sumy lokali "+money(t.ApartmentSum)+"."))
		}
	}
	return issues
}
