package pipeline

import (
	"slices"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

// RunSummary is what an import run reports to the metrics; the use case maps
// it to telemetry.ImportRunSummary (same fields and values).
type RunSummary struct {
	Result   string
	Records  []RecordCount
	Findings []Finding
}

// RecordCount is the records of one entity written with one action.
type RecordCount struct {
	Entity string
	Action string
	Count  int
}

// Finding is one error or warning with its kind.
type Finding struct {
	Severity string
	Kind     string
}

// Run results, entities, actions and severities of the import metrics.
const (
	runSuccess = "success"
	runPartial = "partial"
	runFailure = "failure"

	severityError   = "error"
	severityWarning = "warning"
)

var statsActions = []string{"created", "updated", "skipped", "deleted"}

// Raised before anything is written, or by a transaction that was rolled
// back: the counts of such an HOA were never stored.
var unstoredErrorKinds = []dataimport.ImportErrorKind{
	dataimport.ErrorMissingFiles, dataimport.ErrorDuplicateRecords, dataimport.ErrorBalanceMismatch,
	dataimport.ErrorTransaction, dataimport.ErrorChargeRemovalUnconfirmed,
}

func batchResult(batch dataimport.BatchImportResult) string {
	if batch.Success {
		return runSuccess
	}
	for _, hoa := range batch.Results {
		if len(hoa.Errors) == 0 {
			return runPartial
		}
	}
	return runFailure
}

func statsCounts(stats dataimport.EntityStats) []int {
	return []int{stats.Created, stats.Updated, stats.Skipped, stats.Deleted}
}

func recordsOf(hoa *dataimport.HOAImportResult) []RecordCount {
	for _, err := range hoa.Errors {
		if slices.Contains(unstoredErrorKinds, err.Kind) {
			return nil
		}
	}
	entities := []struct {
		name  string
		stats *dataimport.EntityStats
	}{{"apartment", &hoa.Apartments}, {"charge", hoa.Charges}, {"notification", hoa.Notifications}, {"payment", hoa.Payments}}
	records := []RecordCount{}
	for _, entity := range entities {
		if entity.stats == nil {
			continue
		}
		for i, count := range statsCounts(*entity.stats) {
			records = append(records, RecordCount{Entity: entity.name, Action: statsActions[i], Count: count})
		}
	}
	return records
}

func findingsOf(hoa *dataimport.HOAImportResult) []Finding {
	findings := []Finding{}
	for _, err := range hoa.Errors {
		findings = append(findings, Finding{Severity: severityError, Kind: string(err.Kind)})
	}
	for _, warning := range hoa.Warnings {
		findings = append(findings, Finding{Severity: severityWarning, Kind: string(warning.Kind)})
	}
	return findings
}

// DataImportSummary summarises an import. Batch errors that copy an HOA's
// error carry its hoaId, so they are counted once through that HOA; the
// errors without one are file grouping errors.
func DataImportSummary(batch dataimport.BatchImportResult) RunSummary {
	summary := RunSummary{Result: batchResult(batch), Records: []RecordCount{}, Findings: []Finding{}}
	for _, err := range batch.Errors {
		if err.HoaID == nil {
			summary.Findings = append(summary.Findings, Finding{Severity: severityError, Kind: string(err.Kind)})
		}
	}
	for _, hoa := range batch.Results {
		summary.Records = append(summary.Records, recordsOf(hoa)...)
		summary.Findings = append(summary.Findings, findingsOf(hoa)...)
	}
	return summary
}

// DatabaseValidationSummary summarises a database validation, which writes
// nothing, so it reports findings only.
func DatabaseValidationSummary(batch dataimport.BatchImportResult) RunSummary {
	summary := RunSummary{Result: batchResult(batch), Records: []RecordCount{}, Findings: []Finding{}}
	for _, hoa := range batch.Results {
		summary.Findings = append(summary.Findings, findingsOf(hoa)...)
	}
	return summary
}
