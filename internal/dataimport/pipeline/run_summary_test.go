package pipeline

import (
	"reflect"
	"slices"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

func stats(created int, rest ...int) *dataimport.EntityStats {
	s := dataimport.EntityStats{Created: created}
	values := append(append([]int{}, rest...), 0, 0, 0)
	s.Updated, s.Skipped, s.Deleted = values[0], values[1], values[2]
	s.Total = s.Created + s.Updated + s.Skipped + s.Deleted
	return &s
}

func hoa(id string, errors ...dataimport.ImportErrorItem) *dataimport.HOAImportResult {
	return &dataimport.HOAImportResult{
		HoaID: id, Apartments: *stats(2, 1), Charges: stats(5), Notifications: stats(0, 0, 1), Payments: stats(3),
		Errors: append([]dataimport.ImportErrorItem{}, errors...), Warnings: []dataimport.ImportWarning{},
	}
}

func batch(results []*dataimport.HOAImportResult, errors ...dataimport.ImportError) dataimport.BatchImportResult {
	success := len(errors) == 0
	for _, r := range results {
		success = success && len(r.Errors) == 0
	}
	return dataimport.BatchImportResult{Success: success, Results: results, Errors: errors}
}

func errorItem(kind dataimport.ImportErrorKind) dataimport.ImportErrorItem {
	return dataimport.ImportErrorItem{Kind: kind, Message: "x"}
}

func TestDataImportSummary(t *testing.T) {
	summary := DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1")}))
	if summary.Result != "success" || len(summary.Findings) != 0 || len(summary.Records) != 16 {
		t.Errorf("success: %+v", summary)
	}
	for _, want := range []RecordCount{{"apartment", "created", 2}, {"apartment", "updated", 1}, {"notification", "skipped", 1}} {
		if !slices.Contains(summary.Records, want) {
			t.Errorf("missing %+v", want)
		}
	}

	for _, kind := range []dataimport.ImportErrorKind{"transaction", "missing-files", "duplicate-records", "balance-mismatch", "charge-removal-unconfirmed"} {
		summary = DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem(kind))}))
		if len(summary.Records) != 0 || !reflect.DeepEqual(summary.Findings, []Finding{{"error", string(kind)}}) {
			t.Errorf("%s: %+v", kind, summary)
		}
	}

	summary = DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem("database"))}))
	if len(summary.Records) == 0 || summary.Result != "failure" {
		t.Errorf("database: %+v", summary)
	}

	withCopy := hoa("HOA1", errorItem("database"))
	withCopy.Apartments = *stats(0)
	withCopy.Warnings = []dataimport.ImportWarning{{Kind: "skipped-records", ApartmentExternalID: "A1", Message: "skipped"}}
	file, hoaID := "bad.txt", "HOA1"
	summary = DataImportSummary(batch([]*dataimport.HOAImportResult{withCopy},
		dataimport.ImportError{Kind: "file-error", File: &file, Message: "unknown file"},
		dataimport.ImportError{Kind: "database", HoaID: &hoaID, Message: "copied"}))
	if !reflect.DeepEqual(summary.Findings, []Finding{{"error", "file-error"}, {"error", "database"}, {"warning", "skipped-records"}}) {
		t.Errorf("counted once: %+v", summary.Findings)
	}

	if got := DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1"), hoa("HOA2", errorItem("transaction"))})).Result; got != "partial" {
		t.Errorf("partial: %s", got)
	}
	if got := DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem("transaction"))})).Result; got != "failure" {
		t.Errorf("failure: %s", got)
	}
	if got := DataImportSummary(batch(nil, dataimport.ImportError{Kind: "file-error", File: &file, Message: "unknown"})).Result; got != "failure" {
		t.Errorf("file errors only: %s", got)
	}
}

func TestDatabaseValidationSummary(t *testing.T) {
	h := hoa("HOA1")
	h.Apartments = *stats(4)
	year := 2025
	h.Warnings = []dataimport.ImportWarning{{Kind: "opening-balance-file", ApartmentExternalID: "A1", Year: &year, Message: "differs"}}
	summary := DatabaseValidationSummary(batch([]*dataimport.HOAImportResult{h}))
	if summary.Result != "success" || len(summary.Records) != 0 || !reflect.DeepEqual(summary.Findings, []Finding{{"warning", "opening-balance-file"}}) {
		t.Errorf("findings only: %+v", summary)
	}
	failing := hoa("HOA1", dataimport.ImportErrorItem{Kind: "balance-mismatch", Message: "x", Year: &year})
	summary = DatabaseValidationSummary(batch([]*dataimport.HOAImportResult{failing, hoa("HOA2")}))
	if summary.Result != "partial" || !reflect.DeepEqual(summary.Findings, []Finding{{"error", "balance-mismatch"}}) {
		t.Errorf("partial: %+v", summary)
	}
}
