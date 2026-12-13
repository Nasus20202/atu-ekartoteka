package usecase

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

// measured runs an import run counted by the import metrics, like the old
// measureImportRun: a finished run is summarised, a failed one counted as a
// failure. Without a recorder the run is simply executed.
func measured[T any](ctx context.Context, s *Service, importType telemetry.ImportMetricType,
	run func(context.Context) (T, error), summarise func(T) telemetry.ImportRunSummary) (T, error) {
	if s.Metrics == nil {
		return run(ctx)
	}
	return telemetry.MeasureImportRun(ctx, s.Metrics, logging.New(moduleImport), importType, run, summarise)
}

// toTelemetrySummary maps a pipeline run summary to the telemetry summary.
func toTelemetrySummary(summary pipeline.RunSummary) telemetry.ImportRunSummary {
	records := make([]telemetry.ImportRecordCount, len(summary.Records))
	for i, record := range summary.Records {
		records[i] = telemetry.ImportRecordCount{Entity: record.Entity, Action: record.Action, Count: record.Count}
	}
	findings := make([]telemetry.ImportFinding, len(summary.Findings))
	for i, finding := range summary.Findings {
		findings[i] = telemetry.ImportFinding{Severity: finding.Severity, Kind: finding.Kind}
	}
	return telemetry.ImportRunSummary{
		Result:   telemetry.ImportRunResult(summary.Result),
		Records:  records,
		Findings: findings,
	}
}
