package parse_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
)

func parseUtility(pages ...st.FixturePage) parse.UtilityDocument {
	return parse.UtilityRows(st.FixtureRows(pages...))
}

func messages(problems []settlements.ParseProblem) []string {
	out := []string{}
	for _, p := range problems {
		out = append(out, p.Message)
	}
	return out
}

func TestUtilityRowsStoresWhatIsPrinted(t *testing.T) {
	t.Parallel()
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{}))
	require.Equal(t, 0, len(doc.Problems), "problems: %v", doc.Problems)
	r := doc.Records[0]
	assert.Equal(t, "2022-10-03", r.IssuedOn, "header: %+v", r)
	assert.Equal(t, "-150.4", settlements.FormatDecimal(r.TotalAmount), "header: %+v", r)
	assert.Equal(t, settlements.LineAdvance, r.Lines[0].Kind, "lines: %+v", r.Lines)
	assert.Equal(t, "Zaliczka CW", r.Lines[0].Description, "lines: %+v", r.Lines)
	assert.Equal(t, settlements.LineConsumption, r.Lines[1].Kind, "lines: %+v", r.Lines)
	assert.Equal(t, "Wyrównanie zaliczek CW", r.Lines[1].Description, "lines: %+v", r.Lines)
	assert.Equal(t, "2022-05-01", r.Lines[1].DateFrom, "line: %+v", r.Lines[1])
	assert.Equal(t, "2022-09-30", r.Lines[1].DateTo, "line: %+v", r.Lines[1])
	assert.Equal(t, "10.3", settlements.FormatDecimal(r.Lines[1].Quantity), "line: %+v", r.Lines[1])
	assert.Equal(t, "CW", r.Summaries[0].Code, "summary: %+v", r.Summaries[0])
	assert.Equal(t, "-4.7", settlements.FormatDecimal(r.Summaries[0].Difference), "summary: %+v", r.Summaries[0])
	m := r.Readings[0]
	assert.Equal(t, "CW 01", m.Device, "reading: %+v", m)
	assert.Equal(t, "7000001", m.SerialNumber, "reading: %+v", m)
	assert.Equal(t, "CW 1", m.Label, "reading: %+v", m)
	assert.Equal(t, "m3", m.Unit, "reading: %+v", m)
	assert.Equal(t, "2022-04-30", m.StartDate, "reading: %+v", m)
	assert.Equal(t, "2022-09-30", m.EndDate, "reading: %+v", m)
}

func TestUtilityRows(t *testing.T) {
	t.Parallel()
	withUnknown := st.Spliced(st.UtilityPage(st.UtilityPageOptions{}), 5, st.R("Opłata dodatkowa 12,00"))
	full := st.UtilityPage(st.UtilityPageOptions{})
	tests := []struct {
		name  string
		pages []st.FixturePage
		check func(t *testing.T, doc parse.UtilityDocument)
	}{
		{"stores an amount to pay as positive", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Total: "Razem do zapłaty [lokal]: 12,50"})},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.Equal(t, "12.5", settlements.FormatDecimal(doc.Records[0].TotalAmount))
			}},
		{"keeps a consumption line with no consumption", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Wyrównanie zaliczek ZW", Column: "Do zapłaty", Lines: []string{"01/05/2022 30/09/2022 0,000000 12,00 0,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				l := doc.Records[0].Lines[0]
				assert.Equal(t, settlements.LineConsumption, l.Kind)
				assert.True(t, l.Quantity.IsZero())
			}},
		{"accepts several price periods of one service", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Zaliczka", Lines: []string{"01/05/2022 30/06/2022 6,000000 30,00 180,00", "01/07/2022 30/09/2022 9,000000 32,00 288,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.Equal(t, 0, len(doc.Problems))
				assert.Equal(t, 2, len(doc.Records[0].Lines))
			}},
		{"ignores the text above the owner and after the total", []st.FixturePage{append(full, st.R("Konto: 00 0000 0000 — wpłaty do 10 dnia miesiąca"))},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.Equal(t, 0, len(doc.Problems))
			}},
		{"rejects an unknown row inside a record, naming page and row", []st.FixturePage{full, withUnknown},
			func(t *testing.T, doc parse.UtilityDocument) {
				want := []settlements.ParseProblem{{Kind: settlements.ProblemUnrecognised, Page: settlements.IntPtr(2), Message: "Nierozpoznany wiersz: „Opłata dodatkowa 12,00”"}}
				assert.Equal(t, want, doc.Problems)
			}},
		{"rejects an unknown amount column and its lines", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Rabat", Lines: st.FixtureServices[0].Lines}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				assert.Equal(t, 2, len(got))
				assert.Equal(t, "Nierozpoznany wiersz: „Okres od Okres do Ilość Cena Rabat”", got[0])
				assert.True(t, strings.Contains(got[1], "15,000000"))
			}},
		{"rejects a line with a date that does not exist", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Zaliczka", Lines: []string{"31/02/2022 30/09/2022 1,000000 1,00 1,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.Equal(t, 1, len(doc.Problems))
			}},
		{"rejects a record without a total", []st.FixturePage{full[:len(full)-2]},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				assert.True(t, strings.Contains(got[len(got)-1], "Brak sumy rozliczenia"))
			}},
		{"rejects lines that stand outside any record", []st.FixturePage{full, {st.R("Usługa:Zaliczka CO"), st.R("01/05/2022 30/09/2022 1,000000 1,00 1,00")}},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				assert.Equal(t, 2, len(got))
				assert.True(t, strings.Contains(got[0], "Pozycja poza rozliczeniem"))
			}},
		{"rejects a record without an issue date", []st.FixturePage{full[1:]},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.True(t, strings.Contains(doc.Problems[0].Message, "daty wystawienia"))
			}},
		{"rejects a total of a record without a summary", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Summaries: []string{}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				assert.Equal(t, 0, len(doc.Records))
				assert.True(t, strings.Contains(doc.Problems[0].Message, "Niepełne rozliczenie"))
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, parseUtility(tt.pages...)) })
	}
}

func TestUtilityRowsOverpaidNegativePrintedTotal(t *testing.T) {
	t.Parallel()
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{Total: "Nadpłata [lokal]: -150,40"}))
	require.Equal(t, 0, len(doc.Problems), "problems: %v", doc.Problems)
	got := settlements.FormatDecimal(doc.Records[0].TotalAmount)
	assert.Equal(t, "-150.4", got, "total = %s, want -150.4 (an overpayment, not an amount due)", got)
	totals := doc.Records[0].PageTotals
	assert.Equal(t, 1, len(totals), "pageTotals = %+v, want total -150.4", totals)
	assert.Equal(t, "-150.4", settlements.FormatDecimal(totals[0].Total), "pageTotals = %+v, want total -150.4", totals)
}

func TestUtilityRowsMeterRowWithoutUnitIsAProblem(t *testing.T) {
	t.Parallel()
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{
		Meters: []string{"CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 115,800 10,300"},
	}))
	require.NotEqual(t, 0, len(doc.Problems), "problems: none, readings: %+v", doc.Records[0].Readings)
	assert.Equal(t, 0, len(doc.Records[0].Readings), "readings without a unit were accepted: %+v", doc.Records[0].Readings)
}
