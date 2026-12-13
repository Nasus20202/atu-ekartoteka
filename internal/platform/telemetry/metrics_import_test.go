package telemetry

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestImportInstruments(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	m := NewImportMetrics(provider)
	ctx := context.Background()
	m.RecordRun(ctx, ImportTypeData, ImportPartial, 2500*time.Millisecond)
	m.RecordRecords(ctx, ImportTypeData, ImportRecordCount{"apartment", "created", 1})
	m.RecordFinding(ctx, ImportTypeData, ImportFinding{"error", "database"})

	metrics := collect(t, reader)
	for _, name := range []string{"ekartoteka.import.run", "ekartoteka.import.duration", "ekartoteka.import.records", "ekartoteka.import.findings"} {
		_, ok := metrics[name]
		assert.True(t, ok, "%s not registered", name)
	}
	duration := metrics["ekartoteka.import.duration"]
	assert.Equal(t, "s", duration.Unit, "unit %q", duration.Unit)
	histogram := duration.Data.(metricdata.Histogram[float64])
	bounds := histogram.DataPoints[0].Bounds
	assert.InDelta(t, 0.1, bounds[0], 1e-9, "bounds %v", bounds)
	assert.InDelta(t, float64(300), bounds[len(bounds)-1], 1e-9, "bounds %v", bounds)
	for i := 1; i < len(bounds); i++ {
		assert.Greater(t, bounds[i], bounds[i-1], "bounds not sorted %v", bounds)
	}
	got := histogram.DataPoints[0].Sum
	assert.InDelta(t, 2.5, got, 1e-9, "duration in seconds: %v", got)
	got2 := attributeMap(histogram.DataPoints[0].Attributes)
	assert.Equal(t, key(attrs{"type": "data", "result": "partial"}), key(got2), "duration attributes %v", got2)
}

func TestImportRunCounted(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewImportMetrics(provider).RecordRun(context.Background(), ImportTypeData, ImportPartial, 2500*time.Millisecond)

	v, ok := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "data", "result": "partial"})
	assert.True(t, ok, "run counted")
	assert.InDelta(t, float64(1), v, 1e-9, "run counted")
}

func TestImportRecordsOnlyWhenThereAreSome(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	m := NewImportMetrics(provider)
	m.RecordRecords(context.Background(), ImportTypeSettlement, ImportRecordCount{"utility_settlement", "unchanged", 0})
	m.RecordRecords(context.Background(), ImportTypeSettlement, ImportRecordCount{"utility_settlement", "created", 3})

	got := points(t, reader, "ekartoteka.import.records")
	require.Len(t, got, 1, "got %v", got)
	v, _ := valueOf(got, attrs{"type": "settlement", "entity": "utility_settlement", "action": "created"})
	assert.InDelta(t, float64(3), v, 1e-9, "records %v", got)
}

func TestImportFindingCountedOnce(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewImportMetrics(provider).RecordFinding(context.Background(), ImportTypeSettlementPreview, ImportFinding{"warning", "rounding"})

	v, ok := valueOf(points(t, reader, "ekartoteka.import.findings"), attrs{"type": "settlement_preview", "severity": "warning", "kind": "rounding"})
	assert.True(t, ok, "finding")
	assert.InDelta(t, float64(1), v, 1e-9, "finding")
}

func TestRunResultOf(t *testing.T) {
	t.Parallel()
	cases := []struct {
		complete, anySucceeded bool
		want                   ImportRunResult
	}{
		{true, true, ImportSuccess},
		{true, false, ImportSuccess},
		{false, true, ImportPartial},
		{false, false, ImportFailure},
	}
	for _, tc := range cases {
		got := RunResultOf(tc.complete, tc.anySucceeded)
		assert.Equal(t, tc.want, got, "%v %v: %s", tc.complete, tc.anySucceeded, got)
	}
}

var importSummary = ImportRunSummary{
	Result: ImportPartial,
	Records: []ImportRecordCount{
		{"apartment", "created", 2},
		{"charge", "updated", 0},
	},
	Findings: []ImportFinding{{"error", "database"}, {"warning", "line-total"}},
}

func TestMeasureImportRunRecordsTheSummary(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	logger, _ := bufferLogger()
	var summarised int
	value, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeData,
		func(context.Context) (int, error) { return 1, nil },
		func(v int) ImportRunSummary { summarised = v; return importSummary })

	require.NoError(t, err, "value %v err %v summarised %v", value, err, summarised)
	require.Equal(t, 1, value, "value %v err %v summarised %v", value, err, summarised)
	require.Equal(t, 1, summarised, "value %v err %v summarised %v", value, err, summarised)
	v, _ := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "data", "result": "partial"})
	assert.InDelta(t, float64(1), v, 1e-9, "run")
	got := points(t, reader, "ekartoteka.import.records")
	assert.Len(t, got, 1, "records %v", got)
	got = points(t, reader, "ekartoteka.import.findings")
	assert.Len(t, got, 2, "findings %v", got)
}

func TestMeasureImportRunRecordsAFailureAndReturnsTheError(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	logger, _ := bufferLogger()
	failure := errors.New("database unavailable")
	called := false
	_, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeSettlement,
		func(context.Context) (int, error) { return 0, failure },
		func(int) ImportRunSummary { called = true; return importSummary })

	require.ErrorIs(t, err, failure, "err %v summarised %v", err, called)
	require.False(t, called, "err %v summarised %v", err, called)
	v, _ := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "settlement", "result": "failure"})
	assert.InDelta(t, float64(1), v, 1e-9, "failure counted")
	assert.Equal(t, 0, len(points(t, reader, "ekartoteka.import.records"))+len(points(t, reader, "ekartoteka.import.findings")), "nothing else recorded")
}

func TestMeasureImportRunLogsWhenTheSummaryFails(t *testing.T) {
	t.Parallel()
	_, provider := newReader()
	logger, buf := bufferLogger()
	value, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeDatabaseValidation,
		func(context.Context) (string, error) { return "checked", nil },
		func(string) ImportRunSummary { panic(errors.New("bad summary")) })

	require.NoError(t, err, "value %v err %v", value, err)
	require.Equal(t, "checked", value, "value %v err %v", value, err)
	assert.Contains(t, buf.String(), `"msg":"Recording import metrics failed"`, "log %s", buf.String())
	assert.Contains(t, buf.String(), "bad summary", "log %s", buf.String())
}
