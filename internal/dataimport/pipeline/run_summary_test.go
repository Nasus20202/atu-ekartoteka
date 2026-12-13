package pipeline

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"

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
	t.Parallel()
	summary := DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1")}))
	assert.Equal(t, "success", summary.Result, "success: %+v", summary)
	assert.Equal(t, 0, len(summary.Findings), "success: %+v", summary)
	assert.Equal(t, 16, len(summary.Records), "success: %+v", summary)
	for _, want := range []RecordCount{{"apartment", "created", 2}, {"apartment", "updated", 1}, {"notification", "skipped", 1}} {
		assert.True(t, slices.Contains(summary.Records, want), "missing %+v", want)
	}

	for _, kind := range []dataimport.ImportErrorKind{"transaction", "missing-files", "duplicate-records", "balance-mismatch", "charge-removal-unconfirmed"} {
		summary = DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem(kind))}))
		assert.Equal(t, 0, len(summary.Records), "%s: %+v", kind, summary)
		assert.Equal(t, []Finding{{"error", string(kind)}}, summary.Findings, "%s: %+v", kind, summary)
	}

	summary = DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem("database"))}))
	assert.NotEqual(t, 0, len(summary.Records), "database: %+v", summary)
	assert.Equal(t, "failure", summary.Result, "database: %+v", summary)

	withCopy := hoa("HOA1", errorItem("database"))
	withCopy.Apartments = *stats(0)
	withCopy.Warnings = []dataimport.ImportWarning{{Kind: "skipped-records", ApartmentExternalID: "A1", Message: "skipped"}}
	file, hoaID := "bad.txt", "HOA1"
	summary = DataImportSummary(batch([]*dataimport.HOAImportResult{withCopy},
		dataimport.ImportError{Kind: "file-error", File: &file, Message: "unknown file"},
		dataimport.ImportError{Kind: "database", HoaID: &hoaID, Message: "copied"}))
	assert.Equal(t, []Finding{{"error", "file-error"}, {"error", "database"}, {"warning", "skipped-records"}}, summary.Findings, "counted once: %+v", summary.Findings)

	got := DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1"), hoa("HOA2", errorItem("transaction"))})).Result
	assert.Equal(t, "partial", got, "partial: %s", got)
	got = DataImportSummary(batch([]*dataimport.HOAImportResult{hoa("HOA1", errorItem("transaction"))})).Result
	assert.Equal(t, "failure", got, "failure: %s", got)
	got = DataImportSummary(batch(nil, dataimport.ImportError{Kind: "file-error", File: &file, Message: "unknown"})).Result
	assert.Equal(t, "failure", got, "file errors only: %s", got)
}

func TestDatabaseValidationSummary(t *testing.T) {
	t.Parallel()
	h := hoa("HOA1")
	h.Apartments = *stats(4)
	year := 2025
	h.Warnings = []dataimport.ImportWarning{{Kind: "opening-balance-file", ApartmentExternalID: "A1", Year: &year, Message: "differs"}}
	summary := DatabaseValidationSummary(batch([]*dataimport.HOAImportResult{h}))
	assert.Equal(t, "success", summary.Result, "findings only: %+v", summary)
	assert.Equal(t, 0, len(summary.Records), "findings only: %+v", summary)
	assert.Equal(t, []Finding{{"warning", "opening-balance-file"}}, summary.Findings, "findings only: %+v", summary)
	failing := hoa("HOA1", dataimport.ImportErrorItem{Kind: "balance-mismatch", Message: "x", Year: &year})
	summary = DatabaseValidationSummary(batch([]*dataimport.HOAImportResult{failing, hoa("HOA2")}))
	assert.Equal(t, "partial", summary.Result, "partial: %+v", summary)
	assert.Equal(t, []Finding{{"error", "balance-mismatch"}}, summary.Findings, "partial: %+v", summary)
}
