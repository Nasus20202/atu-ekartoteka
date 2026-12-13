package usecase

import (
	"context"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

func importMetrics(t *testing.T) (*sdkmetric.ManualReader, *telemetry.ImportMetrics) {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	return reader, telemetry.NewImportMetrics(provider)
}

func importPoint(t *testing.T, reader *sdkmetric.ManualReader, name string, attrs map[string]string) float64 {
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

func TestImportMetricsRecorded(t *testing.T) {
	t.Parallel()
	reader, metrics := importMetrics(t)
	db := &fakeDB{}
	service := newService(db)
	service.Metrics = metrics

	result := service.Import(context.Background(), happyFiles(), options(false))
	require.True(t, result.OK, "import = %+v, want success", result.Data)
	require.True(t, result.Data.Success, "import = %+v, want success", result.Data)
	got := importPoint(t, reader, "ekartoteka.import.run", map[string]string{"type": "data", "result": "success"})
	assert.InDelta(t, float64(1), got, 1e-9, "data run = %v, want 1", got)
	got = importPoint(t, reader, "ekartoteka.import.records",
		map[string]string{"type": "data", "entity": "apartment", "action": "created"})
	assert.InDelta(t, float64(1), got, 1e-9, "apartment records = %v, want 1", got)

	stored := seedApartment(t)
	stored.paymentsList = []payments.ImportedPayment{seedStoredPayment()}
	validationService := newService(stored)
	validationService.Metrics = metrics
	validated := validationService.ValidateDatabase(context.Background(), false)
	require.True(t, validated.OK, "validation = %+v, want ok", validated)
	got = importPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "database_validation", "result": "success"})
	assert.InDelta(t, float64(1), got, 1e-9, "database_validation run = %v, want 1", got)
}
