package telemetry

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestImportInstruments(t *testing.T) {
	reader, provider := newReader()
	m := NewImportMetrics(provider)
	ctx := context.Background()
	m.RecordRun(ctx, ImportTypeData, ImportPartial, 2500*time.Millisecond)
	m.RecordRecords(ctx, ImportTypeData, ImportRecordCount{"apartment", "created", 1})
	m.RecordFinding(ctx, ImportTypeData, ImportFinding{"error", "database"})

	metrics := collect(t, reader)
	for _, name := range []string{"ekartoteka.import.run", "ekartoteka.import.duration", "ekartoteka.import.records", "ekartoteka.import.findings"} {
		if _, ok := metrics[name]; !ok {
			t.Errorf("%s not registered", name)
		}
	}
	duration := metrics["ekartoteka.import.duration"]
	if duration.Unit != "s" {
		t.Errorf("unit %q", duration.Unit)
	}
	histogram := duration.Data.(metricdata.Histogram[float64])
	bounds := histogram.DataPoints[0].Bounds
	if bounds[0] != 0.1 || bounds[len(bounds)-1] != 300 {
		t.Errorf("bounds %v", bounds)
	}
	for i := 1; i < len(bounds); i++ {
		if bounds[i] <= bounds[i-1] {
			t.Errorf("bounds not sorted %v", bounds)
		}
	}
	if got := histogram.DataPoints[0].Sum; got != 2.5 {
		t.Errorf("duration in seconds: %v", got)
	}
	if got := attributeMap(histogram.DataPoints[0].Attributes); key(got) != key(attrs{"type": "data", "result": "partial"}) {
		t.Errorf("duration attributes %v", got)
	}
}

func TestImportRunCounted(t *testing.T) {
	reader, provider := newReader()
	NewImportMetrics(provider).RecordRun(context.Background(), ImportTypeData, ImportPartial, 2500*time.Millisecond)

	if v, ok := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "data", "result": "partial"}); !ok || v != 1 {
		t.Error("run counted")
	}
}

func TestImportRecordsOnlyWhenThereAreSome(t *testing.T) {
	reader, provider := newReader()
	m := NewImportMetrics(provider)
	m.RecordRecords(context.Background(), ImportTypeSettlement, ImportRecordCount{"utility_settlement", "unchanged", 0})
	m.RecordRecords(context.Background(), ImportTypeSettlement, ImportRecordCount{"utility_settlement", "created", 3})

	got := points(t, reader, "ekartoteka.import.records")
	if len(got) != 1 {
		t.Fatalf("got %v", got)
	}
	if v, _ := valueOf(got, attrs{"type": "settlement", "entity": "utility_settlement", "action": "created"}); v != 3 {
		t.Errorf("records %v", got)
	}
}

func TestImportFindingCountedOnce(t *testing.T) {
	reader, provider := newReader()
	NewImportMetrics(provider).RecordFinding(context.Background(), ImportTypeSettlementPreview, ImportFinding{"warning", "rounding"})

	if v, ok := valueOf(points(t, reader, "ekartoteka.import.findings"), attrs{"type": "settlement_preview", "severity": "warning", "kind": "rounding"}); !ok || v != 1 {
		t.Error("finding")
	}
}

func TestRunResultOf(t *testing.T) {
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
		if got := RunResultOf(tc.complete, tc.anySucceeded); got != tc.want {
			t.Errorf("%v %v: %s", tc.complete, tc.anySucceeded, got)
		}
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
	reader, provider := newReader()
	logger, _ := bufferLogger()
	var summarised int
	value, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeData,
		func(context.Context) (int, error) { return 1, nil },
		func(v int) ImportRunSummary { summarised = v; return importSummary })

	if err != nil || value != 1 || summarised != 1 {
		t.Fatalf("value %v err %v summarised %v", value, err, summarised)
	}
	if v, _ := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "data", "result": "partial"}); v != 1 {
		t.Error("run")
	}
	if got := points(t, reader, "ekartoteka.import.records"); len(got) != 1 {
		t.Errorf("records %v", got)
	}
	if got := points(t, reader, "ekartoteka.import.findings"); len(got) != 2 {
		t.Errorf("findings %v", got)
	}
}

func TestMeasureImportRunRecordsAFailureAndReturnsTheError(t *testing.T) {
	reader, provider := newReader()
	logger, _ := bufferLogger()
	failure := errors.New("database unavailable")
	called := false
	_, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeSettlement,
		func(context.Context) (int, error) { return 0, failure },
		func(int) ImportRunSummary { called = true; return importSummary })

	if !errors.Is(err, failure) || called {
		t.Fatalf("err %v summarised %v", err, called)
	}
	if v, _ := valueOf(points(t, reader, "ekartoteka.import.run"), attrs{"type": "settlement", "result": "failure"}); v != 1 {
		t.Error("failure counted")
	}
	if len(points(t, reader, "ekartoteka.import.records"))+len(points(t, reader, "ekartoteka.import.findings")) != 0 {
		t.Error("nothing else recorded")
	}
}

func TestMeasureImportRunLogsWhenTheSummaryFails(t *testing.T) {
	_, provider := newReader()
	logger, buf := bufferLogger()
	value, err := MeasureImportRun(context.Background(), NewImportMetrics(provider), logger, ImportTypeDatabaseValidation,
		func(context.Context) (string, error) { return "checked", nil },
		func(string) ImportRunSummary { panic(errors.New("bad summary")) })

	if err != nil || value != "checked" {
		t.Fatalf("value %v err %v", value, err)
	}
	if !strings.Contains(buf.String(), `"msg":"Recording import metrics failed"`) || !strings.Contains(buf.String(), "bad summary") {
		t.Errorf("log %s", buf.String())
	}
}
