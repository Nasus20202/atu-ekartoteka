package parse_test

import (
	"reflect"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
)

const other = "Nowak Jan"

// One service per page with partial summary rows, as after an owner change
func advancePage(owner string) st.FixturePage {
	return st.UtilityPage(st.UtilityPageOptions{
		Owner:     owner,
		Services:  st.FixtureServices[:1],
		Summaries: []string{"CW: 0,000000 - 15,000000 = -15,000000 -480,00"},
		Total:     "Nadpłata [lokal]: 480,00",
	})
}

func consumptionPage(owner string) st.FixturePage {
	return st.UtilityPage(st.UtilityPageOptions{
		Owner:     owner,
		Issued:    "04/10/2022",
		Services:  st.FixtureServices[1:],
		Summaries: []string{"CW: 10,300000 - 0,000000 = 10,300000 329,60"},
		Total:     "Razem do zapłaty [lokal]: 329,60",
	})
}

func TestUtilityRecordsAcrossPages(t *testing.T) {
	t.Run("joins alternating pages into one record per owner", func(t *testing.T) {
		doc := parseUtility(advancePage(""), advancePage(other), consumptionPage(""), consumptionPage(other))
		if len(doc.Problems) != 0 || len(doc.Records) != 2 || doc.Records[0].PrintedOwner != "Kowalska Anna" || doc.Records[1].PrintedOwner != other {
			t.Fatalf("%+v", doc)
		}
		r := doc.Records[0]
		if len(r.Lines) != 2 || len(r.Summaries) != 2 || settlements.FormatDecimal(r.TotalAmount) != "-150.4" || r.IssuedOn != "2022-10-04" {
			t.Errorf("%+v", r)
		}
		if r.PageTotals[0].Page != 1 || r.PageTotals[1].Page != 3 {
			t.Errorf("%+v", r.PageTotals)
		}
	})
	t.Run("keeps a repeated meter row once", func(t *testing.T) {
		if got := parseUtility(advancePage(""), consumptionPage("")).Records[0].Readings; len(got) != 1 {
			t.Error(got)
		}
	})
	t.Run("keeps conflicting meter rows for the checks to report", func(t *testing.T) {
		doc := parseUtility(advancePage(""), st.UtilityPage(st.UtilityPageOptions{
			Services: st.FixtureServices[1:],
			Meters:   []string{"CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 116,000 10,500 m3"},
		}))
		if len(doc.Records[0].Readings) != 2 {
			t.Error(doc.Records[0].Readings)
		}
	})
	t.Run("keeps different periods apart", func(t *testing.T) {
		doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{}), st.UtilityPage(st.UtilityPageOptions{Period: [2]string{"01/10/2022", "31/12/2022"}}))
		if len(doc.Records) != 2 {
			t.Error(doc.Records)
		}
	})
	t.Run("does not change the records it joins", func(t *testing.T) {
		parts := parseUtility(advancePage("")).Records
		parts = append(parts, parseUtility(consumptionPage("")).Records...)
		before := len(parts[0].Lines)
		parse.AssembleUtilityRecords(parts)
		if len(parts[0].Lines) != before {
			t.Error("the first part was changed")
		}
	})
}

func TestDetectDocumentType(t *testing.T) {
	utility, annual := settlements.DocumentUtility, settlements.DocumentAnnual
	tests := []struct {
		name  string
		pages []st.FixturePage
		want  *settlements.DocumentType
	}{
		{"recognises a utility settlement by its service blocks", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{})}, &utility},
		{"recognises an annual settlement that has no title", []st.FixturePage{st.AnnualPage(st.AnnualPageOptions{})}, &annual},
		{"does not rely on a title", []st.FixturePage{{st.R("ROZLICZENIE KOSZTÓW MEDIÓW")}}, nil},
		{"refuses a document that looks like both", []st.FixturePage{st.UtilityPage(st.UtilityPageOptions{}), st.AnnualPage(st.AnnualPageOptions{})}, nil},
	}
	for _, tt := range tests {
		if got := parse.DetectDocumentType(st.FixtureRows(tt.pages...)); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: got %v", tt.name, got)
		}
	}
}
