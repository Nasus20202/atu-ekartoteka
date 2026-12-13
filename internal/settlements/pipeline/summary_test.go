package pipeline

import (
	"reflect"
	"testing"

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
	got := PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile(nil, []settlements.Issue{issue(settlements.IssueRounding, settlements.SeverityWarning)})}})
	want := RunSummary{Result: RunSuccess, Records: []RecordCount{}, Findings: []Finding{{settlements.SeverityWarning, settlements.IssueRounding}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("success: %+v", got)
	}
	got = PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile(nil, nil), previewFile([]settlements.Issue{issue(settlements.IssueUnknownDocument, settlements.SeverityError)}, nil)}})
	if got.Result != RunPartial || !reflect.DeepEqual(got.Findings, []Finding{{settlements.SeverityError, settlements.IssueUnknownDocument}}) {
		t.Errorf("partial: %+v", got)
	}
	if got := PreviewSummary(settlements.PreviewResponse{Files: []settlements.PreviewFileDTO{previewFile([]settlements.Issue{issue(settlements.IssueMatch, settlements.SeverityError)}, nil)}}); got.Result != RunFailure {
		t.Errorf("failure: %+v", got)
	}
}

func TestImportSummary(t *testing.T) {
	got := ImportSummary(ImportRun{
		Response: settlements.ImportResponse{Success: true, Files: []settlements.ImportFileDTO{importedFile(true)}},
		Writes:   []Write{{settlements.DocumentAnnual, stats}},
	})
	want := []RecordCount{{"annual_settlement", "created", 1}, {"annual_settlement", "updated", 0}, {"annual_settlement", "unchanged", 2}}
	if got.Result != RunSuccess || !reflect.DeepEqual(got.Records, want) {
		t.Errorf("success: %+v", got)
	}
	got = ImportSummary(ImportRun{
		Response: settlements.ImportResponse{Files: []settlements.ImportFileDTO{importedFile(true), importedFile(false, issue(settlements.IssueConfirmation, settlements.SeverityError))}},
		Writes:   []Write{{settlements.DocumentUtility, stats}},
	})
	if got.Result != RunPartial || !reflect.DeepEqual(got.Findings, []Finding{{settlements.SeverityError, settlements.IssueConfirmation}}) {
		t.Errorf("partial: %+v", got)
	}
	got = ImportSummary(ImportRun{Response: settlements.ImportResponse{Files: []settlements.ImportFileDTO{importedFile(false, issue(settlements.IssueDatabase, settlements.SeverityError))}}})
	if got.Result != RunFailure || len(got.Records) != 0 || got.Records == nil || !reflect.DeepEqual(got.Findings, []Finding{{settlements.SeverityError, settlements.IssueDatabase}}) {
		t.Errorf("failure: %+v", got)
	}
	got = ImportSummary(ImportRun{Response: settlements.ImportResponse{Success: true}, Removed: &Removed{Utility: 3, Annual: 1}})
	if !reflect.DeepEqual(got.Records, []RecordCount{{"utility_settlement", "deleted", 3}, {"annual_settlement", "deleted", 1}}) {
		t.Errorf("removed: %+v", got.Records)
	}
}
