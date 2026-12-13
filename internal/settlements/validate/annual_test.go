package validate_test

import (
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

const (
	advanceName = "Zaliczka CW"
	basisName   = "Wyrównanie zaliczek CW"
)

// Flat basis 1000: advances of 900 and a settlement of 100; allocation -32
func annualCharges() []settlements.ChargeRow {
	return []settlements.ChargeRow{
		st.ChargeRow("202501", advanceName, "30", "30", "900"),
		st.ChargeRow("202509", basisName, "4", "25", "100"),
		st.ChargeRow("202512", basisName, "-32", "1", "-32"),
	}
}

// Community basis 25000 and amount -800
func community(total string, allocated bool) []settlements.CommunityCharges {
	return []settlements.CommunityCharges{
		{Description: advanceName, Total: dec.MustParse("20000")},
		{Description: basisName, Total: dec.MustParse(total).Sub(dec.MustParse("20000")), Allocated: allocated},
	}
}

func annualRecord(t *testing.T, o st.AnnualPageOptions) *settlements.ParsedAnnualRecord {
	t.Helper()
	r := st.ParsedAnnualRecord(o)
	if r == nil {
		t.Fatal("the page does not parse")
	}
	return r
}

func TestCheckAnnualCharges(t *testing.T) {
	item := annualRecord(t, st.AnnualPageOptions{}).Items[0]
	check := func(charges []settlements.ChargeRow, totals []settlements.CommunityCharges, i settlements.AnnualItem) []settlements.Issue {
		return validate.CheckAnnualCharges(i, charges, totals, ctx)
	}
	all := annualCharges()
	if got := check(all, community("24200", true), item); len(got) != 0 {
		t.Errorf("agree: %v", got)
	}
	// A large overpayment can absorb the amount, so nothing is booked
	if got := check(all[:2], community("24200", true), item); len(got) != 0 {
		t.Errorf("no allocation: %v", got)
	}
	got := check(append(annualCharges(), st.ChargeRow("202512", basisName, "-31.99", "1", "-31.99")), community("24200", true), item)
	if len(got) != 1 || !strings.Contains(got[0].Message, "podstawa lokalu") {
		t.Errorf("closest allocation: %v", got)
	}
	got = check(append(annualCharges()[:2], st.ChargeRow("202512", basisName, "-31.9", "1", "-31.9")), community("24200", true), item)
	if len(got) != 1 || got[0].Severity != settlements.SeverityError || got[0].Kind != settlements.IssueCharges {
		t.Errorf("other December amount: %v", got)
	}
	got = check(all[1:], community("24200", true), item)
	if len(got) != 1 || got[0].Severity != settlements.SeverityError || !strings.Contains(got[0].Message, "podstawa lokalu") {
		t.Errorf("flat basis: %v", got)
	}
	partial := annualRecord(t, st.AnnualPageOptions{Items: []st.FixturePage{st.AnnualItem(st.AnnualItemOptions{Period: [2]string{"01/01/2025", "28/02/2025"}})}}).Items[0]
	got = check([]settlements.ChargeRow{
		st.ChargeRow("202501", advanceName, "30", "30", "1000"),
		st.ChargeRow("202503", advanceName, "30", "30", "500"),
		all[2],
	}, community("24200", true), partial)
	if len(got) != 0 {
		t.Errorf("partial period: %v", got)
	}
	if got := check(all, community("24200.05", true), item); len(got) != 0 {
		t.Errorf("0,05: %v", got)
	}
	got = check(all, community("24200.06", true), item)
	if len(got) != 1 || got[0].Severity != settlements.SeverityWarning || got[0].Kind != settlements.IssueCommunity {
		t.Errorf("0,06: %v", got)
	}
	got = check(nil, community("0", false), item)
	if len(got) != 1 || got[0].Kind != settlements.IssueNotVerified || *got[0].Page != 1 || !strings.Contains(got[0].Message, "Grudzień 2025") {
		t.Errorf("not verified: %v", got)
	}
}

func withItem(o st.AnnualItemOptions, total string) st.AnnualPageOptions {
	return st.AnnualPageOptions{Items: []st.FixturePage{st.AnnualItem(o)}, ApartmentTotal: "Nadpłata [lokal]: " + total + " zł."}
}

func TestCheckAnnualRecord(t *testing.T) {
	check := func(o st.AnnualPageOptions) []settlements.Issue {
		return validate.CheckAnnualRecord(annualRecord(t, o), ctx)
	}
	one := func(got []settlements.Issue, kind settlements.IssueKind, severity settlements.Severity, contains string) {
		t.Helper()
		if len(got) != 1 || got[0].Kind != kind || got[0].Severity != severity || !strings.Contains(got[0].Message, contains) {
			t.Errorf("want one %s %s with %q, got %v", severity, kind, contains, got)
		}
	}
	if got := check(st.AnnualPageOptions{}); len(got) != 0 {
		t.Errorf("adds up: %v", got)
	}
	if got := check(withItem(st.AnnualItemOptions{Result: "Nadpłata [naliczenie]: 32,01 zł."}, "32,01")); len(got) != 0 {
		t.Errorf("0,01: %v", got)
	}
	one(check(withItem(st.AnnualItemOptions{Result: "Nadpłata [naliczenie]: 32,02 zł."}, "32,02")), settlements.IssueRounding, settlements.SeverityWarning, "")
	one(check(withItem(st.AnnualItemOptions{Coefficient: "0,0401"}, "32,00")), settlements.IssueRounding, settlements.SeverityWarning, "współczynnik 0,0401")
	one(check(withItem(st.AnnualItemOptions{CommunityBasis: "0"}, "32,00")), settlements.IssueRounding, settlements.SeverityWarning, "podstawa wspólnoty to 0")
	one(check(st.AnnualPageOptions{ApartmentTotal: "Nadpłata [lokal]: 33,00 zł."}), settlements.IssueRounding, settlements.SeverityWarning, "suma lokalu")
	twice := st.AnnualPageOptions{Items: []st.FixturePage{st.AnnualItem(st.AnnualItemOptions{}), st.AnnualItem(st.AnnualItemOptions{})}, ApartmentTotal: "Nadpłata [lokal]: 64,00 zł."}
	one(check(twice), settlements.IssueInconsistent, settlements.SeverityError, "")
	found := false
	for _, i := range check(withItem(st.AnnualItemOptions{Coefficient: "0,040001"}, "32,00")) {
		found = found || i.Severity == settlements.SeverityError
	}
	if !found {
		t.Error("unstorable values")
	}
}

func TestCheckOwnerTotals(t *testing.T) {
	total := func(value string) []settlements.AnnualOwnerTotal {
		return []settlements.AnnualOwnerTotal{{Page: 2, PrintedOwner: "Kowalska Anna", Total: dec.MustParse(value), ApartmentSum: dec.MustParse("10")}}
	}
	if got := validate.CheckOwnerTotals(total("10.01"), "a.pdf"); len(got) != 0 {
		t.Errorf("0,01: %v", got)
	}
	got := validate.CheckOwnerTotals(total("10.02"), "a.pdf")
	if len(got) != 1 || got[0].Severity != settlements.SeverityError || *got[0].Page != 2 {
		t.Errorf("0,02: %v", got)
	}
}
