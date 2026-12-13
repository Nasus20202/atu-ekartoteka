package usecase

import (
	"context"
	"testing"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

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

func TestImportMetricsRecorded(t *testing.T) {
	reader, metrics := importMetrics(t)
	db := &fakeDB{}
	service := newService(db)
	service.Metrics = metrics

	result := service.Import(context.Background(), happyFiles(), options(false))
	if !result.OK || !result.Data.Success {
		t.Fatalf("import = %+v, want success", result.Data)
	}
	if got := importPoint(t, reader, "ekartoteka.import.run", map[string]string{"type": "data", "result": "success"}); got != 1 {
		t.Errorf("data run = %v, want 1", got)
	}
	if got := importPoint(t, reader, "ekartoteka.import.records",
		map[string]string{"type": "data", "entity": "apartment", "action": "created"}); got != 1 {
		t.Errorf("apartment records = %v, want 1", got)
	}

	stored := seedApartment(t)
	stored.paymentsList = []payments.ImportedPayment{seedStoredPayment()}
	validationService := newService(stored)
	validationService.Metrics = metrics
	validated := validationService.ValidateDatabase(context.Background(), false)
	if !validated.OK {
		t.Fatalf("validation = %+v, want ok", validated)
	}
	if got := importPoint(t, reader, "ekartoteka.import.run",
		map[string]string{"type": "database_validation", "result": "success"}); got != 1 {
		t.Errorf("database_validation run = %v, want 1", got)
	}
}
