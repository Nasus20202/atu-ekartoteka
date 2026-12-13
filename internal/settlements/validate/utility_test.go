package validate_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
)

var ctx = validate.IssueContext{FileName: "a.pdf", Subject: "Lipowa 1"}

func record(t *testing.T, o st.UtilityPageOptions) *settlements.ParsedUtilityRecord {
	t.Helper()
	r := st.ParsedUtilityRecord(o)
	if r == nil {
		t.Fatal("the page does not parse")
	}
	return r
}

func errorsOf(t *testing.T, o st.UtilityPageOptions) []string {
	out := []string{}
	for _, i := range validate.CheckUtilityConsistency(record(t, o), ctx) {
		out = append(out, i.Message)
	}
	return out
}

func warningsOf(t *testing.T, o st.UtilityPageOptions) []settlements.Issue {
	return validate.CheckUtilityWarnings(record(t, o), ctx)
}

func meter(consumption, unit string) string {
	return "CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 115,800 " + consumption + " " + unit
}

func expectOne(t *testing.T, got []string, contains string) {
	t.Helper()
	if len(got) != 1 || !strings.Contains(got[0], contains) {
		t.Errorf("want one message with %q, got %q", contains, got)
	}
}

func TestCheckUtilityConsistency(t *testing.T) {
	adv, cons := st.FixtureServices[0], st.FixtureServices[1]
	if got := errorsOf(t, st.UtilityPageOptions{}); len(got) != 0 {
		t.Errorf("adds up: %q", got)
	}
	if got := warningsOf(t, st.UtilityPageOptions{}); len(got) != 0 {
		t.Errorf("adds up: %v", got)
	}
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Meters: []string{meter("3,000", "m3")}}), "nie jest różnicą odczytów")
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Meters: []string{meter("10,300", "m3"), meter("10,300", "GJ")}}), "sprzeczne wiersze")
	got := errorsOf(t, st.UtilityPageOptions{Services: []st.Service{adv, adv, cons}})
	if !strings.Contains(strings.Join(got, "|"), "występuje dwa razy") {
		t.Errorf("line twice: %q", got)
	}
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Summaries: []string{"CW: 10,300000 - 15,000000 = -4,000000 -150,40"}}), "CW: różnica -4")
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Services: []st.Service{adv}}), "ilość zużycia w pozycjach (0)")
	precise := st.Service{Name: adv.Name, Column: adv.Column, Lines: []string{"01/05/2022 30/09/2022 15,000000 32,000001 480,00"}}
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Services: []st.Service{precise, cons}}), "32,000001")

	abonament := st.UtilityPageOptions{Services: []st.Service{{Name: "Abonament", Column: adv.Column, Lines: adv.Lines}}}
	if got := errorsOf(t, abonament); len(got) != 0 {
		t.Errorf("ungrouped: %q", got)
	}
	w := warningsOf(t, abonament)
	if len(w) != 1 || w[0].Kind != settlements.IssueUngrouped || w[0].Severity != settlements.SeverityWarning || !strings.Contains(w[0].Message, "„Abonament”") {
		t.Errorf("ungrouped warning: %v", w)
	}
}

func kinds(issues []settlements.Issue) []settlements.IssueKind {
	out := []settlements.IssueKind{}
	for _, i := range issues {
		out = append(out, i.Kind)
	}
	return out
}

func TestCheckUtilityWarnings(t *testing.T) {
	line := func(amount string) st.UtilityPageOptions {
		adv := st.FixtureServices[0]
		return st.UtilityPageOptions{Services: []st.Service{
			{Name: adv.Name, Column: adv.Column, Lines: []string{"01/05/2022 30/09/2022 15,000000 32,00 " + amount}},
			st.FixtureServices[1],
		}}
	}
	if got := warningsOf(t, line("480,01")); len(got) != 0 {
		t.Errorf("0,01: %v", got)
	}
	// The line and the difference of the lines are both off
	if got := kinds(warningsOf(t, line("480,02"))); len(got) != 2 || got[0] != settlements.IssueRounding || got[1] != settlements.IssueRounding {
		t.Errorf("0,02: %v", got)
	}
	got := warningsOf(t, st.UtilityPageOptions{Total: "Nadpłata [lokal]: 150,00"})
	if len(got) != 1 || got[0].Kind != settlements.IssueRounding || got[0].Page == nil || *got[0].Page != 1 {
		t.Errorf("total: %v", got)
	}
	got = warningsOf(t, st.UtilityPageOptions{Meters: []string{meter("9,000", "m3")}})
	if len(got) != 1 || got[0].Kind != settlements.IssueMeterBilled || !strings.Contains(got[0].Message, "10,3") {
		t.Errorf("meters: %v", got)
	}
	got = warningsOf(t, st.UtilityPageOptions{Meters: []string{meter("10,300", "m3"), "CW 02 7000002 (CW 2) 30/04/2022 0,000 30/09/2022 0,000 0,000 GJ"}})
	if len(got) != 1 || !strings.Contains(got[0].Message, "różnych jednostkach") {
		t.Errorf("units: %v", got)
	}
}

func TestCheckUtilityCharges(t *testing.T) {
	check := func(charges []settlements.ChargeRow, r *settlements.ParsedUtilityRecord) []settlements.Issue {
		if r == nil {
			r = record(t, st.UtilityPageOptions{})
		}
		return validate.CheckUtilityCharges(r, charges, ctx)
	}
	replace := func(quantity, amount string) []settlements.ChargeRow {
		c := st.UtilityPageCharges()
		return append(c[:len(c)-1], st.ChargeRow("202209", "Wyrównanie zaliczek CW", quantity, "32", amount))
	}
	if got := check(st.UtilityPageCharges(), nil); len(got) != 0 {
		t.Errorf("agree: %v", got)
	}
	if got := check(replace("-4.7", "-150.41"), nil); len(got) != 0 {
		t.Errorf("0,01: %v", got)
	}
	got := check(replace("-4.7", "-150.42"), nil)
	if len(got) != 1 || got[0].Severity != settlements.SeverityError || got[0].Kind != settlements.IssueCharges || !strings.Contains(got[0].Message, "CW: kwota rozliczenia") {
		t.Errorf("0,02: %v", got)
	}
	got = check(replace("-4.6", "-150.4"), nil)
	if len(got) != 1 || !regexp.MustCompile(`w pliku -4,7, w naliczeniach -4,6`).MatchString(got[0].Message) {
		t.Errorf("difference: %v", got)
	}
	got = check(append(st.UtilityPageCharges()[1:], st.ChargeRow("202205", "Fundusz remontowy", "1", "10", "10")), nil)
	if len(got) != 1 || !strings.Contains(got[0].Message, "ilość zaliczek w pliku 15") {
		t.Errorf("advances: %v", got)
	}
	december := record(t, st.UtilityPageOptions{Period: [2]string{"01/12/2022", "31/12/2022"}})
	got = check([]settlements.ChargeRow{
		st.ChargeRow("202212", "Zaliczka CW", "15", "32", "480"),
		st.ChargeRow("202212", "Wyrównanie zaliczek CW", "-4.7", "32", "-150.4"),
		st.ChargeRow("202212", "Wyrównanie zaliczek CW", "12.34", "1", "12.34"),
		st.ChargeRow("202212", "ZW - woda bezzwrotna", "2", "5", "10"),
	}, december)
	if len(got) != 0 {
		t.Errorf("allocation: %v", got)
	}
	got = check(st.UtilityPageCharges()[1:], nil)
	if len(got) != 1 || got[0].Kind != settlements.IssueNotVerified || got[0].Severity != settlements.SeverityWarning || !strings.Contains(got[0].Message, "Maj 2022") {
		t.Errorf("missing month: %v", got)
	}
	ungrouped := record(t, st.UtilityPageOptions{Services: []st.Service{{Name: "Abonament", Column: "Zaliczka", Lines: st.FixtureServices[0].Lines}}})
	if got := check(nil, ungrouped); len(got) != 0 {
		t.Errorf("ungrouped: %v", got)
	}
}
