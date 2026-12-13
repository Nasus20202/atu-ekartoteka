package parse_test

import (
	"reflect"
	"strings"
	"testing"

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
	doc := parseAnnual(page())
	if len(doc.Problems) != 0 {
		t.Fatal(doc.Problems)
	}
	r := doc.Records[0]
	if r.PrintedOwner != "Kowalska Anna" || r.ApartmentLabel != "Lipowa 5 / 1" ||
		r.Address != (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"}) ||
		r.PeriodFrom != "2025-01-01" || r.PeriodTo != "2025-12-31" || r.IssuedOn != "2026-01-29" {
		t.Errorf("%+v", r)
	}
	i := r.Items[0]
	if i.Title != "ROZLICZENIE KOSZTÓW CW ZA ROK 2025 - CIEPŁA WODA" || i.BasisDescription != "Wyrównanie zaliczek CW" {
		t.Errorf("%+v", i)
	}
	got := []string{settlements.FormatDecimal(i.CommunityAmount), settlements.FormatDecimal(i.FlatBasis), settlements.FormatDecimal(i.CommunityBasis), settlements.FormatDecimal(i.Coefficient), settlements.FormatDecimal(i.Amount)}
	if !reflect.DeepEqual(got, []string{"-800", "1000", "25000", "0.04", "-32"}) {
		t.Error(got)
	}
	if settlements.FormatDecimal(doc.OwnerTotals[0].ApartmentSum) != "-32" {
		t.Error(doc.OwnerTotals)
	}
}

func secondApartment() st.FixturePage {
	p := st.Spliced(page(), -2, append(append(st.FixturePage{st.R("Lokal: Lipowa 5 / P1")}, parking()...), st.R("Do zapłaty [lokal]: 50,00 zł."))...)
	p[len(p)-2] = st.R("Do zapłaty [Klient]: 18,00 zł.")
	return p
}

func TestAnnualRows(t *testing.T) {
	continued := append(parking(), st.R("Do zapłaty [lokal]: 18,00 zł."), st.R("Do zapłaty [Klient]: 18,00 zł."))
	full := page()
	tests := []struct {
		name  string
		pages []st.FixturePage
		check func(t *testing.T, doc parse.AnnualDocument)
	}{
		{"reads a building number with a letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 22 B / 15"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if doc.Records[0].Address != (settlements.ApartmentAddress{Street: "Lipowa", Building: "22 B", Number: "15"}) {
					t.Error(doc.Records[0].Address)
				}
			}},
		{"reads a building number with a Polish letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 22 Ł / 1"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if doc.Records[0].Address != (settlements.ApartmentAddress{Street: "Lipowa", Building: "22 Ł", Number: "1"}) {
					t.Error(doc.Records[0].Address)
				}
			}},
		{"reads a flat number with a Polish letter", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "Lipowa 5 / 1ż"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if doc.Records[0].Address != (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1ż"}) {
					t.Error(doc.Records[0].Address)
				}
			}},
		{"keeps items that continue on the next page", []st.FixturePage{full[:len(full)-3], continued},
			func(t *testing.T, doc parse.AnnualDocument) {
				if len(doc.Problems) != 0 || len(doc.Records) != 1 || doc.Records[0].Items[0].Page != 1 || doc.Records[0].Items[1].Page != 2 ||
					settlements.FormatDecimal(doc.Records[0].TotalAmount) != "18" {
					t.Errorf("%+v", doc)
				}
			}},
		{"takes the period from the item dates", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Items: []st.FixturePage{st.AnnualItem(st.AnnualItemOptions{Period: [2]string{"01/01/2025", "28/02/2025"}})}})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if doc.Records[0].PeriodFrom != "2025-01-01" || doc.Records[0].PeriodTo != "2025-02-28" {
					t.Error(doc.Records[0])
				}
			}},
		{"reads several apartments of one owner", []st.FixturePage{secondApartment()},
			func(t *testing.T, doc parse.AnnualDocument) {
				if len(doc.Problems) != 0 || len(doc.Records) != 2 || doc.Records[0].ApartmentLabel != "Lipowa 5 / 1" || doc.Records[1].ApartmentLabel != "Lipowa 5 / P1" ||
					doc.Records[1].PrintedOwner != "Kowalska Anna" || len(doc.OwnerTotals) != 1 || settlements.FormatDecimal(doc.OwnerTotals[0].ApartmentSum) != "18" {
					t.Errorf("%+v", doc)
				}
			}},
		{"keeps each owner apart", []st.FixturePage{page(), st.AnnualPage(st.AnnualPageOptions{Owner: other})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if doc.Records[0].PrintedOwner != "Kowalska Anna" || doc.Records[1].PrintedOwner != other {
					t.Error(doc.Records)
				}
			}},
		{"rejects an item with a missing part", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Items: []st.FixturePage{
			st.Filtered(st.AnnualItem(st.AnnualItemOptions{}), func(r st.FixtureRow) bool { return !strings.HasPrefix(r.Text, "Za okres") })}})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if len(doc.Problems) == 0 {
					t.Error("no problems")
				}
			}},
		{"rejects an apartment without a readable owner", []st.FixturePage{st.Filtered(page(), func(r st.FixtureRow) bool { return !strings.HasPrefix(r.Text, "ul. ") })},
			func(t *testing.T, doc parse.AnnualDocument) {
				if !strings.Contains(doc.Problems[0].Message, "Nie można odczytać lokalu lub właściciela") {
					t.Error(doc.Problems)
				}
			}},
		{"rejects an unreadable apartment", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{Apartment: "garaż"})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if !strings.Contains(doc.Problems[0].Message, "Nie można odczytać lokalu") {
					t.Error(doc.Problems)
				}
			}},
		{"rejects a missing owner total", []st.FixturePage{full[:len(full)-2]},
			func(t *testing.T, doc parse.AnnualDocument) {
				if !strings.Contains(doc.Problems[len(doc.Problems)-1].Message, "Brak sumy rozliczenia") {
					t.Error(doc.Problems)
				}
			}},
		{"does not give the next owner to an apartment without an owner total", []st.FixturePage{full[:len(full)-2], st.AnnualPage(st.AnnualPageOptions{Owner: other})},
			func(t *testing.T, doc parse.AnnualDocument) {
				if len(doc.Problems) == 0 {
					t.Error("no problems")
				}
			}},
		{"rejects results that stand outside any record", []st.FixturePage{page(), {st.R("Do zapłaty [naliczenie]: 1,00 zł.")}},
			func(t *testing.T, doc parse.AnnualDocument) {
				if !strings.Contains(doc.Problems[0].Message, "Pozycja poza rozliczeniem") {
					t.Error(doc.Problems)
				}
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
				if !reflect.DeepEqual(doc.Problems[0], want) {
					t.Error(doc.Problems)
				}
			}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { tt.check(t, parseAnnual(tt.pages...)) })
	}
}
