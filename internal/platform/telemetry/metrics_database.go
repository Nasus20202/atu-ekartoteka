package telemetry

import (
	"context"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

const (
	appMeterName = "atu-ekartoteka"
	attrTable    = "table"
)

// TrackedTables are the `table` labels of ekartoteka.db.size, in the order
// they are counted and observed.
var TrackedTables = []string{
	"homeownersAssociation",
	"apartment",
	"charge",
	"chargeNotification",
	"payment",
	"utilitySettlement",
	"meterReading",
	"annualCostSettlement",
	"user",
	"voting",
	"votingBallot",
	"votingConfirmation",
}

// RowCounter counts the rows of one tracked table, named by its label
// (TrackedTables). The adapter maps the label to the table ("user" -> "User").
type RowCounter func(ctx context.Context, table string) (int64, error)

// RegisterDatabaseMetrics adds the ekartoteka.db.size gauge on provider (the
// global one when nil). The counts are read now and every
// CountRefreshInterval; the callback reports the cache. A failed count is
// logged and the table keeps its last value, or is left out until it first
// succeeds. Call stop at shutdown.
func RegisterDatabaseMetrics(ctx context.Context, provider metric.MeterProvider, count RowCounter, logger *zap.Logger) (stop func(), err error) {
	return registerDatabaseMetrics(ctx, provider, count, logger, CountRefreshInterval)
}

func registerDatabaseMetrics(ctx context.Context, provider metric.MeterProvider, count RowCounter, logger *zap.Logger, interval time.Duration) (func(), error) {
	gauge, err := meterOf(provider, appMeterName).Float64ObservableGauge("ekartoteka.db.size",
		metric.WithDescription("Number of rows in database tables"),
	)
	if err != nil {
		return nil, err
	}

	var mu sync.Mutex
	counts := map[string]int64{}
	update := func(ctx context.Context) {
		for _, table := range TrackedTables {
			rows, countErr := count(ctx, table)
			if countErr != nil {
				logger.Error("Failed to update count for table "+table, zap.Error(countErr))
				continue
			}
			mu.Lock()
			counts[table] = rows
			mu.Unlock()
		}
	}

	stop := startRefresher(ctx, interval, update)
	registration, err := meterOf(provider, appMeterName).RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		mu.Lock()
		defer mu.Unlock()
		for _, table := range TrackedTables {
			if rows, ok := counts[table]; ok {
				observer.ObserveFloat64(gauge, float64(rows), metric.WithAttributes(attribute.String(attrTable, table)))
			}
		}
		return nil
	}, gauge)
	if err != nil {
		stop()
		return nil, err
	}
	return func() {
		stop()
		_ = registration.Unregister()
	}, nil
}
