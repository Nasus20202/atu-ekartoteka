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

// The reader drops the small legend before the rows reach the parser
func parseAnnual(pages ...st.FixturePage) parse.AnnualDocument {
	filtered := make([]st.FixturePage, len(pages))
	for i, p := range pages {
		filtered[i] = st.WithoutLegend(p)
	}
	return parse.AnnualRows(st.FixtureRows(filtered...))
}

func page() st.FixturePage { return st.AnnualPage(st.AnnualPageOptions{}) }

func parking() st.FixturePage {
	return st.AnnualItem(st.AnnualItemOptions{
		Title: "ROZLICZENIE KOSZTÓW MIEJSCA PARKINGOWEGO ZA ROK 2025", CommunityAmount: "1000,00",
		FlatBasis: "480", Coefficient: "0,0500", CommunityBasis: "9600",
		Basis: "Opłata za miejsce parkingowe", Result: "Do zapłaty [naliczenie]: 50,00 zł.",
	})
}

func TestAnnualRowsStoresAnItem(t *testing.T) {
	t.Parallel()
	doc := parseAnnual(page())
	require.Equal(t, 0, len(doc.Problems))
	r := doc.Records[0]
	assert.Equal(t, "Kowalska Anna", r.PrintedOwner, "%+v", r)
	assert.Equal(t, "Lipowa 5 / 1", r.ApartmentLabel, "%+v", r)
	assert.Equal(t, (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"}), r.Address, "%+v", r)
	assert.Equal(t, "2025-01-01", r.PeriodFrom, "%+v", r)
	assert.Equal(t, "2025-12-31", r.PeriodTo, "%+v", r)
	assert.Equal(t, "2026-01-29", r.IssuedOn, "%+v", r)
	i := r.Items[0]
	assert.Equal(t, "ROZLICZENIE KOSZTÓW CW ZA ROK 2025 - CIEPŁA WODA", i.Title, "%+v", i)
	assert.Equal(t, "Wyrównanie zaliczek CW", i.BasisDescription, "%+v", i)
	got := []string{settlements.FormatDecimal(i.CommunityAmount), settlements.FormatDecimal(i.FlatBasis), settlements.FormatDecimal(i.CommunityBasis), settlements.FormatDecimal(i.Coefficient), settlements.FormatDecimal(i.Amount)}
	assert.Equal(t, []string{"-800", "1000", "25000", "0.04", "-32"}, got)
	assert.Equal(t, "-32", settlements.FormatDecimal(doc.OwnerTotals[0].ApartmentSum))
}

func secondApartment() st.FixturePage {
	p := st.Spliced(page(), -2, append(append(st.FixturePage{st.R("Lokal: Lipowa 5 / P1")}, parking()...), st.R("Do zapłaty [lokal]: 50,00 zł."))...)
	p[len(p)-2] = st.R("Do zapłaty [Klient]: 18,00 zł.")
	return p
}

func TestAnnualRows(t *testing.T) {
	t.Parallel()
	continued := append(parking(), st.R("Do zapłaty [lokal]: 18,00 zł."), st.R("Do zapłaty [Klient]: 18,00 zł."))
	full := page()
	tests := []struct {
		name  string
		pages []st.FixturePage
		check func(t *testing.T, doc parse.AnnualDocument)
	}{
		{"reads a building number with a letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 22 B / 15"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, (settlements.ApartmentAddress{Street: "Lipowa", Building: "22 B", Number: "15"}), doc.Records[0].Address)
			}},
		{"reads a building number with a Polish letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 22 Ł / 1"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, (settlements.ApartmentAddress{Street: "Lipowa", Building: "22 Ł", Number: "1"}), doc.Records[0].Address)
			}},
		{"reads a flat number with a Polish letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 5 / 1ż"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1ż"}), doc.Records[0].Address)
			}},
		{"keeps items that continue on the next page", []st.FixturePage{full[:len(full)-3], continued},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, 0, len(doc.Problems), "%+v", doc)
				assert.Equal(t, 1, len(doc.Records), "%+v", doc)
				assert.Equal(t, 1, doc.Records[0].Items[0].Page, "%+v", doc)
				assert.Equal(t, 2, doc.Records[0].Items[1].Page, "%+v", doc)
				assert.Equal(t, "18", settlements.FormatDecimal(doc.Records[0].TotalAmount), "%+v", doc)
			}},
		{"takes the period from the item dates", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Items: []st.FixturePage{st.AnnualItem(st.AnnualItemOptions{Period: [2]string{"01/01/2025", "28/02/2025"}})}})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, "2025-01-01", doc.Records[0].PeriodFrom)
				assert.Equal(t, "2025-02-28", doc.Records[0].PeriodTo)
			}},
		{"reads several apartments of one owner", []st.FixturePage{secondApartment()},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, 0, len(doc.Problems), "%+v", doc)
				assert.Equal(t, 2, len(doc.Records), "%+v", doc)
				assert.Equal(t, "Lipowa 5 / 1", doc.Records[0].ApartmentLabel, "%+v", doc)
				assert.Equal(t, "Lipowa 5 / P1", doc.Records[1].ApartmentLabel, "%+v", doc)
				assert.Equal(t, "Kowalska Anna", doc.Records[1].PrintedOwner, "%+v", doc)
				assert.Equal(t, 1, len(doc.OwnerTotals), "%+v", doc)
				assert.Equal(t, "18", settlements.FormatDecimal(doc.OwnerTotals[0].ApartmentSum), "%+v", doc)
			}},
		{"keeps each owner apart", []st.FixturePage{page(), st.AnnualPage(st.AnnualPageOptions{Owner: other})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.Equal(t, "Kowalska Anna", doc.Records[0].PrintedOwner)
				assert.Equal(t, other, doc.Records[1].PrintedOwner)
			}},
		{"rejects an item with a missing part", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Items: []st.FixturePage{
			st.Filtered(st.AnnualItem(st.AnnualItemOptions{}), func(r st.FixtureRow) bool { return !strings.HasPrefix(r.Text, "Za okres") })}})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.NotEqual(t, 0, len(doc.Problems), "no problems")
			}},
		{"rejects an apartment without a readable owner", []st.FixturePage{st.Filtered(page(), func(r st.FixtureRow) bool { return !strings.HasPrefix(r.Text, "ul. ") })},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.True(t, strings.Contains(doc.Problems[0].Message, "Nie można odczytać lokalu lub właściciela"))
			}},
		{"rejects an unreadable apartment", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "garaż"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.True(t, strings.Contains(doc.Problems[0].Message, "Nie można odczytać lokalu"))
			}},
		{"rejects a missing owner total", []st.FixturePage{full[:len(full)-2]},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.True(t, strings.Contains(doc.Problems[len(doc.Problems)-1].Message, "Brak sumy rozliczenia"))
			}},
		{"does not give the next owner to an apartment without an owner total", []st.FixturePage{full[:len(full)-2], st.AnnualPage(st.AnnualPageOptions{Owner: other})},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.NotEqual(t, 0, len(doc.Problems), "no problems")
			}},
		{"rejects results that stand outside any record", []st.FixturePage{page(), {st.R("Do zapłaty [naliczenie]: 1,00 zł.")}},
			func(t *testing.T, doc parse.AnnualDocument) {
				assert.True(t, strings.Contains(doc.Problems[0].Message, "Pozycja poza rozliczeniem"))
			}},
	}
	for _, text := range []string{"Opłata dodatkowa 1,00", "Współczynnik ustalony wg: CO opłata stała"} {
		tests = append(tests, struct {
			name  string
			pages []st.FixturePage
			check func(t *testing.T, doc parse.AnnualDocument)
		}{"rejects " + text + " inside an item", []st.FixturePage{st.Spliced(page(), -3, st.R(text))},
			func(t *testing.T, doc parse.AnnualDocument) {
				want := settlements.ParseProblem{Kind: settlements.ProblemUnrecognised, Page: settlements.IntPtr(1), Message: "Nierozpoznany wiersz: „" + text + "”"}
				assert.Equal(t, want, doc.Problems[0])
			}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, parseAnnual(tt.pages...)) })
	}
}
