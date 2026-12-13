package pdfreader

import (
	"os"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
)

// printouts are a few real settlement printouts kept as fixtures; the
// expected values below are read from the printed pages by hand.
func readPrintout(t *testing.T, name string) settlements.ParsedDocument {
	t.Helper()
	data, err := os.ReadFile("../testdata/printouts/" + name + ".pdf")
	if err != nil {
		t.Fatal(err)
	}
	return parse.SettlementPDF(New(), data)
}

func TestUtilityPrintoutWithNegativeOverpaidTotal(t *testing.T) {
	doc := readPrintout(t, "utility-negative-total")
	if doc.Type == nil || *doc.Type != settlements.DocumentUtility {
		t.Fatalf("type = %v", doc.Type)
	}
	if len(doc.Problems) != 0 {
		t.Fatalf("problems: %v", doc.Problems)
	}
	if len(doc.UtilityRecords) != 1 {
		t.Fatalf("records: %d", len(doc.UtilityRecords))
	}
	record := doc.UtilityRecords[0]
	// The printout shows "Nadpłata [lokal]: -150,40": an overpayment, so the
	// stored total is negative in both the record and its page total.
	if got := record.TotalAmount.StringFixed(2); got != "-150.40" {
		t.Errorf("totalAmount = %s, want -150.40", got)
	}
	if len(record.PageTotals) != 1 || record.PageTotals[0].Total.StringFixed(2) != "-150.40" {
		t.Errorf("pageTotals = %+v, want total -150.40", record.PageTotals)
	}
	if record.PrintedOwner != "Kowalska Anna" || len(record.Lines) != 2 || len(record.Readings) != 1 {
		t.Errorf("record: %+v", record)
	}
	reading := record.Readings[0]
	if reading.Unit != "m3" || reading.Consumption.String() != "10.3" {
		t.Errorf("reading: %+v", reading)
	}
}

func TestAnnualPrintoutRecord(t *testing.T) {
	doc := readPrintout(t, "annual-annotated")
	if doc.Type == nil || *doc.Type != settlements.DocumentAnnual {
		t.Fatalf("type = %v", doc.Type)
	}
	if len(doc.Problems) != 0 {
		t.Fatalf("problems: %v", doc.Problems)
	}
	if len(doc.AnnualRecords) != 1 {
		t.Fatalf("records: %d", len(doc.AnnualRecords))
	}
	record := doc.AnnualRecords[0]
	if record.Address != (settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"}) {
		t.Errorf("address: %+v", record.Address)
	}
	if len(record.Items) != 1 || record.TotalAmount.StringFixed(2) != "-32.00" {
		t.Errorf("record items=%d total=%s", len(record.Items), record.TotalAmount)
	}
	if len(doc.OwnerTotals) != 1 || doc.OwnerTotals[0].ApartmentSum.StringFixed(2) != "-32.00" {
		t.Errorf("ownerTotals: %+v", doc.OwnerTotals)
	}
}
