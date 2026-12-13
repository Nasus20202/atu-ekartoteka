package validate_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
)

var ctx = validate.IssueContext{FileName: "a.pdf", Subject: "Lipowa 1"}

func record(t *testing.T, o st.UtilityPageOptions) *settlements.ParsedUtilityRecord {
	t.Helper()
	r := st.ParsedUtilityRecord(o)
	require.NotNil(t, r, "the page does not parse")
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
	assert.Equal(t, 1, len(got), "want one message with %q, got %q", contains, got)
	assert.True(t, strings.Contains(got[0], contains), "want one message with %q, got %q", contains, got)
}

func TestCheckUtilityConsistency(t *testing.T) {
	t.Parallel()
	adv, cons := st.FixtureServices[0], st.FixtureServices[1]
	got := errorsOf(t, st.UtilityPageOptions{})
	assert.Equal(t, 0, len(got), "adds up: %q", got)
	got22 := warningsOf(t, st.UtilityPageOptions{})
	assert.Equal(t, 0, len(got22), "adds up: %v", got22)
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Meters: []string{meter("3,000", "m3")}}), "nie jest różnicą odczytów")
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Meters: []string{meter("10,300", "m3"), meter("10,300", "GJ")}}), "sprzeczne wiersze")
	got = errorsOf(t, st.UtilityPageOptions{Services: []st.Service{adv, adv, cons}})
	assert.True(t, strings.Contains(strings.Join(got, "|"), "występuje dwa razy"), "line twice: %q", got)
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Summaries: []string{"CW: 10,300000 - 15,000000 = -4,000000 -150,40"}}), "CW: różnica -4")
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Services: []st.Service{adv}}), "ilość zużycia w pozycjach (0)")
	precise := st.Service{Name: adv.Name, Column: adv.Column, Lines: []string{"01/05/2022 30/09/2022 15,000000 32,000001 480,00"}}
	expectOne(t, errorsOf(t, st.UtilityPageOptions{Services: []st.Service{precise, cons}}), "32,000001")

	abonament := st.UtilityPageOptions{Services: []st.Service{{Name: "Abonament", Column: adv.Column, Lines: adv.Lines}}}
	got = errorsOf(t, abonament)
	assert.Equal(t, 0, len(got), "ungrouped: %q", got)
	w := warningsOf(t, abonament)
	assert.Equal(t, 1, len(w), "ungrouped warning: %v", w)
	assert.Equal(t, settlements.IssueUngrouped, w[0].Kind, "ungrouped warning: %v", w)
	assert.Equal(t, settlements.SeverityWarning, w[0].Severity, "ungrouped warning: %v", w)
	assert.True(t, strings.Contains(w[0].Message, "„Abonament”"), "ungrouped warning: %v", w)
}

func kinds(issues []settlements.Issue) []settlements.IssueKind {
	out := []settlements.IssueKind{}
	for _, i := range issues {
		out = append(out, i.Kind)
	}
	return out
}

func TestCheckUtilityWarnings(t *testing.T) {
	t.Parallel()
	line := func(amount string) st.UtilityPageOptions {
		adv := st.FixtureServices[0]
		return st.UtilityPageOptions{Services: []st.Service{
			{Name: adv.Name, Column: adv.Column, Lines: []string{"01/05/2022 30/09/2022 15,000000 32,00 " + amount}},
			st.FixtureServices[1],
		}}
	}
	got := warningsOf(t, line("480,01"))
	assert.Equal(t, 0, len(got), "0,01: %v", got)
	// The line and the difference of the lines are both off
	got2 := kinds(warningsOf(t, line("480,02")))
	assert.Equal(t, 2, len(got2), "0,02: %v", got2)
	assert.Equal(t, settlements.IssueRounding, got2[0], "0,02: %v", got2)
	assert.Equal(t, settlements.IssueRounding, got2[1], "0,02: %v", got2)
	got = warningsOf(t, st.UtilityPageOptions{Total: "Nadpłata [lokal]: 150,00"})
	assert.Equal(t, 1, len(got), "total: %v", got)
	assert.Equal(t, settlements.IssueRounding, got[0].Kind, "total: %v", got)
	assert.NotNil(t, got[0].Page, "total: %v", got)
	assert.Equal(t, 1, *got[0].Page, "total: %v", got)
	got = warningsOf(t, st.UtilityPageOptions{Meters: []string{meter("9,000", "m3")}})
	assert.Equal(t, 1, len(got), "meters: %v", got)
	assert.Equal(t, settlements.IssueMeterBilled, got[0].Kind, "meters: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "10,3"), "meters: %v", got)
	got = warningsOf(t, st.UtilityPageOptions{Meters: []string{meter("10,300", "m3"), "CW 02 7000002 (CW 2) 30/04/2022 0,000 30/09/2022 0,000 0,000 GJ"}})
	assert.Equal(t, 1, len(got), "units: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "różnych jednostkach"), "units: %v", got)
}

func TestCheckUtilityCharges(t *testing.T) {
	t.Parallel()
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
	got := check(st.UtilityPageCharges(), nil)
	assert.Equal(t, 0, len(got), "agree: %v", got)
	got = check(replace("-4.7", "-150.41"), nil)
	assert.Equal(t, 0, len(got), "0,01: %v", got)
	got = check(replace("-4.7", "-150.42"), nil)
	assert.Equal(t, 1, len(got), "0,02: %v", got)
	assert.Equal(t, settlements.SeverityError, got[0].Severity, "0,02: %v", got)
	assert.Equal(t, settlements.IssueCharges, got[0].Kind, "0,02: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "CW: kwota rozliczenia"), "0,02: %v", got)
	got = check(replace("-4.6", "-150.4"), nil)
	assert.Equal(t, 1, len(got), "difference: %v", got)
	assert.True(t, regexp.MustCompile(`w pliku -4,7, w naliczeniach -4,6`).MatchString(got[0].Message), "difference: %v", got)
	got = check(append(st.UtilityPageCharges()[1:], st.ChargeRow("202205", "Fundusz remontowy", "1", "10", "10")), nil)
	assert.Equal(t, 1, len(got), "advances: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "ilość zaliczek w pliku 15"), "advances: %v", got)
	december := record(t, st.UtilityPageOptions{Period: [2]string{"01/12/2022", "31/12/2022"}})
	got = check([]settlements.ChargeRow{
		st.ChargeRow("202212", "Zaliczka CW", "15", "32", "480"),
		st.ChargeRow("202212", "Wyrównanie zaliczek CW", "-4.7", "32", "-150.4"),
		st.ChargeRow("202212", "Wyrównanie zaliczek CW", "12.34", "1", "12.34"),
		st.ChargeRow("202212", "ZW - woda bezzwrotna", "2", "5", "10"),
	}, december)
	assert.Equal(t, 0, len(got), "allocation: %v", got)
	got = check(st.UtilityPageCharges()[1:], nil)
	assert.Equal(t, 1, len(got), "missing month: %v", got)
	assert.Equal(t, settlements.IssueNotVerified, got[0].Kind, "missing month: %v", got)
	assert.Equal(t, settlements.SeverityWarning, got[0].Severity, "missing month: %v", got)
	assert.True(t, strings.Contains(got[0].Message, "Maj 2022"), "missing month: %v", got)
	ungrouped := record(t, st.UtilityPageOptions{Services: []st.Service{{Name: "Abonament", Column: "Zaliczka", Lines: st.FixtureServices[0].Lines}}})
	got = check(nil, ungrouped)
	assert.Equal(t, 0, len(got), "ungrouped: %v", got)
}
