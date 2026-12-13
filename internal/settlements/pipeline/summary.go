// Package pipeline holds the database-free steps of the settlement import:
// the run summaries that the import metrics record.
package pipeline

import (
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

// RunResult is how an import run ended.
type RunResult string

// Run results.
const (
	RunSuccess RunResult = "success"
	RunPartial RunResult = "partial"
	RunFailure RunResult = "failure"
)

// RunResultOf is runResultOf of the import metrics.
func RunResultOf(complete, anySucceeded bool) RunResult {
	switch {
	case complete:
		return RunSuccess
	case anySucceeded:
		return RunPartial
	default:
		return RunFailure
	}
}

// RecordCount is how many records of an entity an action touched.
type RecordCount struct {
	Entity string `json:"entity"`
	Action string `json:"action"`
	Count  int    `json:"count"`
}

// Finding is the severity and kind of one reported finding.
type Finding struct {
	Severity settlements.Severity  `json:"severity"`
	Kind     settlements.IssueKind `json:"kind"`
}

// RunSummary is what the import metrics record of a run.
type RunSummary struct {
	Result   RunResult     `json:"result"`
	Records  []RecordCount `json:"records"`
	Findings []Finding     `json:"findings"`
}

// Write is a file whose records were stored, with the counts of what was
// stored.
type Write struct {
	DocumentType settlements.DocumentType
	Stats        settlements.ImportStats
}

// Removed counts the stored settlements a clean import removed of each kind.
type Removed struct {
	Utility int
	Annual  int
}

// ImportRun is the outcome of an import. Removed is nil unless a clean import
// removed settlements.
type ImportRun struct {
	Response settlements.ImportResponse
	Writes   []Write
	Removed  *Removed
}

var entityByDocument = map[settlements.DocumentType]string{
	settlements.DocumentUtility: "utility_settlement",
	settlements.DocumentAnnual:  "annual_settlement",
}

func findings(errors, warnings []settlements.Issue) []Finding {
	out := []Finding{}
	for _, i := range errors {
		out = append(out, Finding{settlements.SeverityError, i.Kind})
	}
	for _, i := range warnings {
		out = append(out, Finding{settlements.SeverityWarning, i.Kind})
	}
	return out
}

// PreviewSummary summarises a preview: it succeeds for the files without
// errors and writes nothing.
func PreviewSummary(response settlements.PreviewResponse) RunSummary {
	complete, anyClean := true, false
	all := []Finding{}
	for _, f := range response.Files {
		clean := len(f.Errors) == 0
		complete, anyClean = complete && clean, anyClean || clean
		all = append(all, findings(f.Errors, f.Warnings)...)
	}
	return RunSummary{Result: RunResultOf(complete, anyClean), Records: []RecordCount{}, Findings: all}
}

// ImportSummary summarises an import: the records written of each imported
// file by its document type, then those a clean import removed.
func ImportSummary(run ImportRun) RunSummary {
	anyImported := false
	all := []Finding{}
	for _, f := range run.Response.Files {
		anyImported = anyImported || f.Imported
		all = append(all, findings(f.Errors, f.Warnings)...)
	}
	records := []RecordCount{}
	for _, w := range run.Writes {
		entity := entityByDocument[w.DocumentType]
		records = append(records,
			RecordCount{entity, "created", w.Stats.Created},
			RecordCount{entity, "updated", w.Stats.Updated},
			RecordCount{entity, "unchanged", w.Stats.Unchanged},
		)
	}
	if run.Removed != nil {
		records = append(records,
			RecordCount{entityByDocument[settlements.DocumentUtility], "deleted", run.Removed.Utility},
			RecordCount{entityByDocument[settlements.DocumentAnnual], "deleted", run.Removed.Annual},
		)
	}
	return RunSummary{Result: RunResultOf(run.Response.Success, anyImported), Records: records, Findings: all}
}
