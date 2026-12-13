package pipeline

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func issue(kind settlements.IssueKind, severity settlements.Severity) settlements.Issue {
	return settlements.Issue{Kind: kind, Severity: severity, FileName: "rozliczenie.pdf", Message: "x"}
}

var stats = settlements.ImportStats{Created: 1, Unchanged: 2}

func previewFile(errors, warnings []settlements.Issue) settlements.PreviewFileDTO {
	utility := settlements.DocumentUtility
	return settlements.PreviewFileDTO{FileName: "rozliczenie.pdf", DocumentType: &utility, Errors: errors, Warnings: warnings}
}

func importedFile(imported bool, errors ...settlements.Issue) settlements.ImportFileDTO {
	return settlements.ImportFileDTO{FileName: "rozliczenie.pdf", Imported: imported, Stats: stats, Errors: errors}
}

func TestPreviewSummary(t *testing.T) {
	t.Parallel()
	got := PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile(nil, []settlements.Issue{issue(settlements.IssueRounding, settlements.SeverityWarning)})}})
	want := RunSummary{Result: RunSuccess, Records: []RecordCount{}, Findings: []Finding{{settlements.SeverityWarning, settlements.IssueRounding}}}
	assert.Equal(t, want, got, "success: %+v", got)
	got = PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile(nil, nil), previewFile([]settlements.Issue{issue(settlements.IssueUnknownDocument, settlements.SeverityError)}, nil)}})
	assert.Equal(t, RunPartial, got.Result, "partial: %+v", got)
	assert.Equal(t, []Finding{{settlements.SeverityError, settlements.IssueUnknownDocument}}, got.Findings, "partial: %+v", got)
	got = PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile([]settlements.Issue{issue(settlements.IssueMatch, settlements.SeverityError)}, nil)}})
	assert.Equal(t, RunFailure, got.Result, "failure: %+v", got)
}

func TestImportSummary(t *testing.T) {
	t.Parallel()
	got := ImportSummary(ImportRun{
		Response: settlements.ImportResponse{Success: true, Files: []settlements.ImportFileDTO{importedFile(true)}},
		Writes:   []Write{{settlements.DocumentAnnual, stats}},
	})
	want := []RecordCount{{"annual_settlement", "created", 1}, {"annual_settlement", "updated", 0}, {"annual_settlement", "unchanged", 2}}
	assert.Equal(t, RunSuccess, got.Result, "success: %+v", got)
	assert.Equal(t, want, got.Records, "success: %+v", got)
	got = ImportSummary(ImportRun{
		Response: settlements.ImportResponse{Files: []settlements.ImportFileDTO{importedFile(true), importedFile(false, issue(settlements.IssueConfirmation, settlements.SeverityError))}},
		Writes:   []Write{{settlements.DocumentUtility, stats}},
	})
	assert.Equal(t, RunPartial, got.Result, "partial: %+v", got)
	assert.Equal(t, []Finding{{settlements.SeverityError, settlements.IssueConfirmation}}, got.Findings, "partial: %+v", got)
	got = ImportSummary(ImportRun{Response: settlements.ImportResponse{Files: []settlements.ImportFileDTO{importedFile(false, issue(settlements.IssueDatabase, settlements.SeverityError))}}})
	assert.Equal(t, RunFailure, got.Result, "failure: %+v", got)
	assert.Equal(t, 0, len(got.Records), "failure: %+v", got)
	assert.NotNil(t, got.Records, "failure: %+v", got)
	assert.Equal(t, []Finding{{settlements.SeverityError, settlements.IssueDatabase}}, got.Findings, "failure: %+v", got)
	got = ImportSummary(ImportRun{Response: settlements.ImportResponse{Success: true}, Removed: &Removed{Utility: 3, Annual: 1}})
	assert.Equal(t, []RecordCount{{"utility_settlement", "deleted", 3}, {"annual_settlement", "deleted", 1}}, got.Records, "removed: %+v", got.Records)
}
