package telemetry

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const (
	importMeterName = "ekartoteka.import"
	attrEntity      = "entity"
	attrAction      = "action"
	attrSeverity    = "severity"
	attrKind        = "kind"
)

// From a fraction of a second for one small file to minutes for a full batch.
var importDurationBoundaries = []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 120, 300}

// ImportMetricType is the `type` attribute of the import metrics.
type ImportMetricType string

// ImportRunResult is the `result` attribute of an import run.
type ImportRunResult string

// The import runs.
const (
	ImportTypeData               ImportMetricType = "data"
	ImportTypeDatabaseValidation ImportMetricType = "database_validation"
	ImportTypeSettlementPreview  ImportMetricType = "settlement_preview"
	ImportTypeSettlement         ImportMetricType = "settlement"
)

// The results of an import run.
const (
	ImportSuccess ImportRunResult = "success"
	ImportPartial ImportRunResult = "partial"
	ImportFailure ImportRunResult = "failure"
)

// ImportRecordCount is the number of records of one entity (apartment, charge,
// notification, payment, utility_settlement, annual_settlement) written with
// one action (created, updated, skipped, deleted, unchanged).
type ImportRecordCount struct {
	Entity string
	Action string
	Count  int
}

// ImportFinding is one error or warning with its kind.
type ImportFinding struct {
	Severity string
	Kind     string
}

// ImportRunSummary describes a finished run.
type ImportRunSummary struct {
	Result   ImportRunResult
	Records  []ImportRecordCount
	Findings []ImportFinding
}

// ImportMetrics counts, times and summarises import runs.
type ImportMetrics struct {
	run      metric.Float64Counter
	duration metric.Float64Histogram
	records  metric.Float64Counter
	findings metric.Float64Counter
}

// NewImportMetrics creates the instruments on provider (the global one when nil).
func NewImportMetrics(provider metric.MeterProvider) *ImportMetrics {
	meter := meterOf(provider, importMeterName)
	duration, _ := meter.Float64Histogram("ekartoteka.import.duration",
		metric.WithDescription("Duration of import runs"),
		metric.WithUnit("s"),
		metric.WithExplicitBucketBoundaries(importDurationBoundaries...),
	)
	return &ImportMetrics{
		run:      counter(meter, "ekartoteka.import.run", "Number of import runs"),
		duration: duration,
		records:  counter(meter, "ekartoteka.import.records", "Records written by imports"),
		findings: counter(meter, "ekartoteka.import.findings", "Errors and warnings reported by imports"),
	}
}

// RecordRun counts a run and records its duration in seconds.
func (m *ImportMetrics) RecordRun(ctx context.Context, importType ImportMetricType, result ImportRunResult, elapsed time.Duration) {
	attributes := metric.WithAttributes(
		attribute.String(attrType, string(importType)),
		attribute.String(attrResult, string(result)),
	)
	m.run.Add(ctx, 1, attributes)
	m.duration.Record(ctx, elapsed.Seconds(), attributes)
}

// RecordRecords adds the records of a run only when there are some.
func (m *ImportMetrics) RecordRecords(ctx context.Context, importType ImportMetricType, record ImportRecordCount) {
	if record.Count <= 0 {
		return
	}
	m.records.Add(ctx, float64(record.Count), metric.WithAttributes(
		attribute.String(attrType, string(importType)),
		attribute.String(attrEntity, record.Entity),
		attribute.String(attrAction, record.Action),
	))
}

// RecordFinding counts one finding by severity and kind.
func (m *ImportMetrics) RecordFinding(ctx context.Context, importType ImportMetricType, finding ImportFinding) {
	m.findings.Add(ctx, 1, metric.WithAttributes(
		attribute.String(attrType, string(importType)),
		attribute.String(attrSeverity, finding.Severity),
		attribute.String(attrKind, finding.Kind),
	))
}

// RunResultOf returns the result of a run: complete runs succeed; a run that
// stopped short is partial when part of it succeeded.
func RunResultOf(complete, anySucceeded bool) ImportRunResult {
	if complete {
		return ImportSuccess
	}
	if anySucceeded {
		return ImportPartial
	}
	return ImportFailure
}

func (m *ImportMetrics) recordCompletedRun(ctx context.Context, importType ImportMetricType, summary ImportRunSummary, elapsed time.Duration) {
	m.RecordRun(ctx, importType, summary.Result, elapsed)
	for _, record := range summary.Records {
		m.RecordRecords(ctx, importType, record)
	}
	for _, finding := range summary.Findings {
		m.RecordFinding(ctx, importType, finding)
	}
}
