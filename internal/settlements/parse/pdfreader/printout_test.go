package pdfreader

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"

	"github.com/stretchr/testify/assert"
)

// printouts are a few real settlement printouts kept as fixtures; the
// expected values below are read from the printed pages by hand.
func readPrintout(t *testing.T, name string) settlements.ParsedDocument {
	t.Helper()
	data, err := os.ReadFile("../testdata/printouts/" + name + ".pdf")
	require.NoError(t, err)
	return parse.SettlementPDF(New(), data)
}

func TestUtilityPrintoutWithNegativeOverpaidTotal(t *testing.T) {
	t.Parallel()
	doc := readPrintout(t, "utility-negative-total")
	require.NotNil(t, doc.Type, "type = %v", doc.Type)
	require.Equal(t, settlements.DocumentUtility, *doc.Type, "type = %v", doc.Type)
	require.Empty(t, doc.Problems, "problems: %v", doc.Problems)
	require.Len(t, doc.UtilityRecords, 1, "records: %d", len(doc.UtilityRecords))
	record := doc.UtilityRecords[0]
	// The printout shows "Nadpłata [lokal]: -150,40": an overpayment, so the
	// stored total is negative in both the record and its page total.
	got := record.TotalAmount.StringFixed(2)
	assert.Equal(t, "-150.40", got, "totalAmount = %s, want -150.40", got)
	assert.Len(t, record.PageTotals, 1, "pageTotals = %+v, want total -150.40", record.PageTotals)
	assert.Equal(t, "-150.40", record.PageTotals[0].Total.StringFixed(2), "pageTotals = %+v, want total -150.40", record.PageTotals)
	assert.Equal(t, "Kowalska Anna", record.PrintedOwner, "record: %+v", record)
	assert.Len(t, record.Lines, 2, "record: %+v", record)
	assert.Len(t, record.Readings, 1, "record: %+v", record)
	reading := record.Readings[0]
	assert.Equal(t, "m3", reading.Unit, "reading: %+v", reading)
	assert.Equal(t, "10.3", reading.Consumption.String(), "reading: %+v", reading)
}

func TestAnnualPrintoutRecord(t *testing.T) {
	t.Parallel()
	doc := readPrintout(t, "annual-annotated")
	require.NotNil(t, doc.Type, "type = %v", doc.Type)
	require.Equal(t, settlements.DocumentAnnual, *doc.Type, "type = %v", doc.Type)
	require.Empty(t, doc.Problems, "problems: %v", doc.Problems)
	require.Len(t, doc.AnnualRecords, 1, "records: %d", len(doc.AnnualRecords))
	record := doc.AnnualRecords[0]
	assert.Equal(t, (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"}), record.Address, "address: %+v", record.Address)
	assert.Len(t, record.Items, 1, "record items=%d total=%s", len(record.Items), record.TotalAmount)
	assert.Equal(t, "-32.00", record.TotalAmount.StringFixed(2), "record items=%d total=%s", len(record.Items), record.TotalAmount)
	assert.Len(t, doc.OwnerTotals, 1, "ownerTotals: %+v", doc.OwnerTotals)
	assert.Equal(t, "-32.00", doc.OwnerTotals[0].ApartmentSum.StringFixed(2), "ownerTotals: %+v", doc.OwnerTotals)
}
