package usecase

import (
	"context"
	"errors"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func settlementMetrics(t *testing.T) (*sdkmetric.ManualReader, *telemetry.ImportMetrics) {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	return reader, telemetry.NewImportMetrics(provider)
}

func settlementPoint(t *testing.T, reader *sdkmetric.ManualReader, name string, attrs map[string]string) float64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &data); err != nil {
		t.Fatal(err)
	}
	for _, scope := range data.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name != name {
				continue
			}
			sum, ok := metric.Data.(metricdata.Sum[float64])
			if !ok {
				t.Fatalf("%s: unexpected data %T", name, metric.Data)
			}
			for _, point := range sum.DataPoints {
				got := map[string]string{}
				for _, kv := range point.Attributes.ToSlice() {
					got[string(kv.Key)] = kv.Value.String()
				}
				if len(got) == len(attrs) {
					match := true
					for key, value := range attrs {
						if got[key] != value {
							match = false
						}
					}
					if match {
						return point.Value
					}
				}
			}
		}
	}
	return 0
}

func TestSettlementImportMetricsRecorded(t *testing.T) {
	reader, metrics := settlementMetrics(t)
	s := utilityService(utilityImporter())
	s.Metrics = metrics
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	preview := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	if !preview.OK {
		t.Fatalf("preview = %+v", preview)
	}
	if got := settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement_preview", "result": "success"}); got != 1 {
		t.Errorf("preview run = %v, want 1", got)
	}

	result := s.ImportSettlements(context.Background(), uploads, nil, settlements.StandardImport, now)
	if !result.OK || !result.Data.Success {
		t.Fatalf("import = %+v, want success", result)
	}
	if got := settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement", "result": "success"}); got != 1 {
		t.Errorf("settlement run = %v, want 1", got)
	}
	if got := settlementPoint(t, reader, "ekartoteka.import.records",
		map[string]string{"type": "settlement", "entity": "utility_settlement", "action": "created"}); got != 1 {
		t.Errorf("created records = %v, want 1", got)
	}

	// A store failure counts the preview run as a failure.
	broken := utilityService(utilityImporter())
	broken.Importer.(*fakeImporter).err = errors.New("boom")
	broken.Metrics = metrics
	if result := broken.PreviewSettlements(context.Background(), uploads, settlements.StandardImport); result.OK {
		t.Fatal("broken preview must fail")
	}
	if got := settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement_preview", "result": "failure"}); got != 1 {
		t.Errorf("failed preview run = %v, want 1", got)
	}
}
