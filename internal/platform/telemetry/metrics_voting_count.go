package telemetry

import (
	"context"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

// VotingCounter returns the number of votings per VotingStatus enum value
// (DRAFT, ACTIVE, CLOSED, ARCHIVED) from one grouped query; a missing status
// counts 0.
type VotingCounter func(ctx context.Context) (map[string]int64, error)

// RegisterVotingCountMetrics adds the ekartoteka.voting.count gauge on
// provider (the global one when nil). The counts are read now and every
// CountRefreshInterval; the callback reports the cache. Nothing is reported
// until a read succeeds, and a failed refresh keeps the last good counts.
// Call stop at shutdown.
func RegisterVotingCountMetrics(ctx context.Context, provider metric.MeterProvider, count VotingCounter, logger *zap.Logger) (stop func(), err error) {
	return registerVotingCountMetrics(ctx, provider, count, logger, CountRefreshInterval)
}

func registerVotingCountMetrics(ctx context.Context, provider metric.MeterProvider, count VotingCounter, logger *zap.Logger, interval time.Duration) (func(), error) {
	meter := meterOf(provider, appMeterName)
	gauge, err := meter.Float64ObservableGauge("ekartoteka.voting.count",
		metric.WithDescription("Number of votings per status"),
	)
	if err != nil {
		return nil, err
	}

	var mu sync.Mutex
	var latest map[string]int64
	update := func(ctx context.Context) {
		counts, countErr := count(ctx)
		if countErr != nil {
			logger.Error("Failed to update voting counts", zap.Error(countErr))
			return
		}
		mu.Lock()
		latest = counts
		mu.Unlock()
	}

	stop := startRefresher(ctx, interval, update)
	registration, err := meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		mu.Lock()
		defer mu.Unlock()
		if latest == nil {
			return nil
		}
		for _, status := range votingStatuses {
			observer.ObserveFloat64(gauge, float64(latest[status.enum]), metric.WithAttributes(attribute.String(attrStatus, status.label)))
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
