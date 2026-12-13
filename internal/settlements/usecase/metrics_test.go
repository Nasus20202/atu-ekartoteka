package usecase

import (
	"context"
	"errors"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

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
	err := reader.Collect(context.Background(), &data)
	require.NoError(t, err)
	for _, scope := range data.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name != name {
				continue
			}
			sum, ok := metric.Data.(metricdata.Sum[float64])
			require.True(t, ok, "%s: unexpected data %T", name, metric.Data)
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
	t.Parallel()
	reader, metrics := settlementMetrics(t)
	s := utilityService(utilityImporter())
	s.Metrics = metrics
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	preview := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	require.True(t, preview.OK, "preview = %+v", preview)
	got := settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement_preview", "result": "success"})
	assert.InDelta(t, float64(1), got, 1e-9, "preview run = %v, want 1", got)

	result := s.ImportSettlements(context.Background(), uploads, nil, settlements.StandardImport, now)
	require.True(t, result.OK, "import = %+v, want success", result)
	require.True(t, result.Data.Success, "import = %+v, want success", result)
	got = settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement", "result": "success"})
	assert.InDelta(t, float64(1), got, 1e-9, "settlement run = %v, want 1", got)
	got = settlementPoint(t, reader, "ekartoteka.import.records",
		map[string]string{"type": "settlement", "entity": "utility_settlement", "action": "created"})
	assert.InDelta(t, float64(1), got, 1e-9, "created records = %v, want 1", got)

	// A store failure counts the preview run as a failure.
	broken := utilityService(utilityImporter())
	broken.Importer.(*fakeImporter).err = errors.New("boom")
	broken.Metrics = metrics
	result2 := broken.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	require.False(t, result2.OK, "broken preview must fail")
	got = settlementPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "settlement_preview", "result": "failure"})
	assert.InDelta(t, float64(1), got, 1e-9, "failed preview run = %v, want 1", got)
}
