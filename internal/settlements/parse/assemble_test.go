package parse_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"

	"github.com/stretchr/testify/require"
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
	t.Parallel()
	t.Run("joins alternating pages into one record per owner", func(t *testing.T) {
		doc := parseUtility(advancePage(""), advancePage(other), consumptionPage(""), consumptionPage(other))
		require.Equal(t, 0, len(doc.Problems), "%+v", doc)
		require.Equal(t, 2, len(doc.Records), "%+v", doc)
		require.Equal(t, "Kowalska Anna", doc.Records[0].PrintedOwner, "%+v", doc)
		require.Equal(t, other, doc.Records[1].PrintedOwner, "%+v", doc)
		r := doc.Records[0]
		assert.Equal(t, 2, len(r.Lines), "%+v", r)
		assert.Equal(t, 2, len(r.Summaries), "%+v", r)
		assert.Equal(t, "-150.4", settlements.FormatDecimal(r.TotalAmount), "%+v", r)
		assert.Equal(t, "2022-10-04", r.IssuedOn, "%+v", r)
		assert.Equal(t, 1, r.PageTotals[0].Page, "%+v", r.PageTotals)
		assert.Equal(t, 3, r.PageTotals[1].Page, "%+v", r.PageTotals)
	})
	t.Run("keeps a repeated meter row once", func(t *testing.T) {
		got := parseUtility(advancePage(""), consumptionPage("")).Records[0].Readings
		assert.Equal(t, 1, len(got))
	})
	t.Run("keeps conflicting meter rows for the checks to report", func(t *testing.T) {
		doc := parseUtility(advancePage(""), st.UtilityPage(st.UtilityPageOptions{
			Services: st.FixtureServices[1:],
			Meters:   []string{"CW 01 7000001 (CW 1) 30/04/2022 105,500 30/09/2022 116,000 10,500 m3"},
		}))
		assert.Equal(t, 2, len(doc.Records[0].Readings))
	})
	t.Run("keeps different periods apart", func(t *testing.T) {
		doc := parseUtility(st.UtilityPage(st.UtilityPageOptions{}), st.UtilityPage(st.UtilityPageOptions{Period: [2]string{"01/10/2022", "31/12/2022"}}))
		assert.Equal(t, 2, len(doc.Records))
	})
	t.Run("does not change the records it joins", func(t *testing.T) {
		parts := parseUtility(advancePage("")).Records
		parts = append(parts, parseUtility(consumptionPage("")).Records...)
		before := len(parts[0].Lines)
		parse.AssembleUtilityRecords(parts)
		assert.Equal(t, before, len(parts[0].Lines), "the first part was changed")
	})
}

func TestDetectDocumentType(t *testing.T) {
	t.Parallel()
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
		got := parse.DetectDocumentType(st.FixtureRows(tt.pages...))
		assert.Equal(t, tt.want, got, "%s: got %v", tt.name, got)
	}
}
