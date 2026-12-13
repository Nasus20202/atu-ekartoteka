package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

// registerGauges registers the database gauges that have a counter and
// returns a function that stops their refreshers.
func registerGauges(ctx context.Context, cfg Config, provider metric.MeterProvider, logger *zap.Logger) (stop func()) {
	metricsLogger := cfg.MetricsLogger
	if metricsLogger == nil {
		metricsLogger = logger
	}
	// The refreshers outlive the start-up context; shutdown stops them.
	ctx = context.WithoutCancel(ctx)

	var stops []func()
	if cfg.CountRows != nil {
		if stopRows, err := RegisterDatabaseMetrics(ctx, provider, cfg.CountRows, metricsLogger); err == nil {
			stops = append(stops, stopRows)
		} else {
			logger.Error("Database metrics not registered", zap.Error(err))
		}
	}
	if cfg.CountVotings != nil {
		if stopVotings, err := RegisterVotingCountMetrics(ctx, provider, cfg.CountVotings, metricsLogger); err == nil {
			stops = append(stops, stopVotings)
		} else {
			logger.Error("Voting count metrics not registered", zap.Error(err))
		}
	}
	if cfg.CountRows != nil || cfg.CountVotings != nil {
		logger.Info("Database metrics registered")
	}
	return func() {
		for _, stopOne := range stops {
			stopOne()
		}
	}
}
