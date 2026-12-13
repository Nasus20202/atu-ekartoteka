package parse_test

import (
	"reflect"
	"strings"
	"testing"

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
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{}))
	if len(doc.Problems) != 0 {
		t.Fatalf("problems: %v", doc.Problems)
	}
	r := doc.Records[0]
	if r.IssuedOn != "2022-10-03" || settlements.FormatDecimal(r.TotalAmount) != "-150.4" {
		t.Errorf("header: %+v", r)
	}
	if r.Lines[0].Kind != settlements.LineAdvance || r.Lines[0].Description != "Zaliczka CW" ||
		r.Lines[1].Kind != settlements.LineConsumption || r.Lines[1].Description != "Wyrównanie zaliczek CW" {
		t.Errorf("lines: %+v", r.Lines)
	}
	if r.Lines[1].DateFrom != "2022-05-01" || r.Lines[1].DateTo != "2022-09-30" || settlements.FormatDecimal(r.Lines[1].Quantity) != "10.3" {
		t.Errorf("line: %+v", r.Lines[1])
	}
	if r.Summaries[0].Code != "CW" || settlements.FormatDecimal(r.Summaries[0].Difference) != "-4.7" {
		t.Errorf("summary: %+v", r.Summaries[0])
	}
	m := r.Readings[0]
	if m.Device != "CW 01" || m.SerialNumber != "7000001" || m.Label != "CW 1" || m.Unit != "m3" ||
		m.StartDate != "2022-04-30" || m.EndDate != "2022-09-30" {
		t.Errorf("reading: %+v", m)
	}
}

func TestUtilityRows(t *testing.T) {
	withUnknown := st.Spliced(st.UtilityPage(st.UtilityPageOptions{}), 5, st.R("Opłata dodatkowa 12,00"))
	full := st.UtilityPage(st.UtilityPageOptions{})
	tests := []struct {
		name  string
		pages []st.FixturePage
		check func(t *testing.T, doc parse.UtilityDocument)
	}{
		{"stores an amount to pay as positive", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Total: "Razem do zapłaty [lokal]: 12,50"})},
			func(t *testing.T, doc parse.UtilityDocument) {
				if settlements.FormatDecimal(doc.Records[0].TotalAmount) != "12.5" {
					t.Error(doc.Records[0].TotalAmount)
				}
			}},
		{"keeps a consumption line with no consumption", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Wyrównanie zaliczek ZW", Column: "Do zapłaty", Lines: []string{"01/05/2022 30/09/2022 0,000000 12,00 0,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				l := doc.Records[0].Lines[0]
				if l.Kind != settlements.LineConsumption || !l.Quantity.IsZero() {
					t.Error(l)
				}
			}},
		{"accepts several price periods of one service", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Zaliczka", Lines: []string{"01/05/2022 30/06/2022 6,000000 30,00 180,00", "01/07/2022 30/09/2022 9,000000 32,00 288,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				if len(doc.Problems) != 0 || len(doc.Records[0].Lines) != 2 {
					t.Error(doc)
				}
			}},
		{"ignores the text above the owner and after the total", []st.FixturePage{append(full, st.R("Konto: 00 0000 0000 — wpłaty do 10 dnia miesiąca"))},
			func(t *testing.T, doc parse.UtilityDocument) {
				if len(doc.Problems) != 0 {
					t.Error(doc.Problems)
				}
			}},
		{"rejects an unknown row inside a record, naming page and row", []st.FixturePage{full, withUnknown},
			func(t *testing.T, doc parse.UtilityDocument) {
				want := []settlements.ParseProblem{{Kind: settlements.ProblemUnrecognised, Page: settlements.IntPtr(2), Message: "Nierozpoznany wiersz: „Opłata dodatkowa 12,00”"}}
				if !reflect.DeepEqual(doc.Problems, want) {
					t.Error(doc.Problems)
				}
			}},
		{"rejects an unknown amount column and its lines", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Rabat", Lines: st.FixtureServices[0].Lines}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				if len(got) != 2 || got[0] != "Nierozpoznany wiersz: „Okres od Okres do Ilość Cena Rabat”" || !strings.Contains(got[1], "15,000000") {
					t.Error(got)
				}
			}},
		{"rejects a line with a date that does not exist", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Services: []st.Service{
			{Name: "Zaliczka CW", Column: "Zaliczka", Lines: []string{"31/02/2022 30/09/2022 1,000000 1,00 1,00"}}}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				if len(doc.Problems) != 1 {
					t.Error(doc.Problems)
				}
			}},
		{"rejects a record without a total", []st.FixturePage{full[:len(full)-2]},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				if !strings.Contains(got[len(got)-1], "Brak sumy rozliczenia") {
					t.Error(got)
				}
			}},
		{"rejects lines that stand outside any record", []st.FixturePage{full, {st.R("Usługa:Zaliczka CO"), st.R("01/05/2022 30/09/2022 1,000000 1,00 1,00")}},
			func(t *testing.T, doc parse.UtilityDocument) {
				got := messages(doc.Problems)
				if len(got) != 2 || !strings.Contains(got[0], "Pozycja poza rozliczeniem") {
					t.Error(got)
				}
			}},
		{"rejects a record without an issue date", []st.FixturePage{full[1:]},
			func(t *testing.T, doc parse.UtilityDocument) {
				if !strings.Contains(doc.Problems[0].Message, "daty wystawienia") {
					t.Error(doc.Problems)
				}
			}},
		{"rejects a total of a record without a summary", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{Summaries: []string{}})},
			func(t *testing.T, doc parse.UtilityDocument) {
				if len(doc.Records) != 0 || !strings.Contains(doc.Problems[0].Message, "Niepełne rozliczenie") {
					t.Error(doc)
				}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, parseUtility(tt.pages...)) })
	}
}

func TestUtilityRowsOverpaidNegativePrintedTotal(t *testing.T) {
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{Total: "Nadpłata [lokal]: -150,40"}))
	if len(doc.Problems) != 0 {
		t.Fatalf("problems: %v", doc.Problems)
	}
	if got := settlements.FormatDecimal(doc.Records[0].TotalAmount); got != "-150.4" {
		t.Errorf("total = %s, want -150.4 (an overpayment, not an amount due)", got)
	}
	totals := doc.Records[0].PageTotals
	if len(totals) != 1 || settlements.FormatDecimal(totals[0].Total) != "-150.4" {
		t.Errorf("pageTotals = %+v, want total -150.4", totals)
	}
}

func TestUtilityRowsMeterRowWithoutUnitIsAProblem(t *testing.T) {
	doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{
		Meters: []string{"CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 115,800 10,300"},
	}))
	if len(doc.Problems) == 0 {
		t.Fatalf("problems: none, readings: %+v", doc.Records[0].Readings)
	}
	if len(doc.Records[0].Readings) != 0 {
		t.Errorf("readings without a unit were accepted: %+v", doc.Records[0].Readings)
	}
}
