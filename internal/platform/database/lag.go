package database

import (
	"context"
	"database/sql"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

const (
	replicaLagMetric     = "ekartoteka.db.replica_lag"
	readerFallbackMetric = "ekartoteka.db.reader_fallback"
	databaseMeterScope   = "github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	lagCacheTTL          = 2 * time.Second
	lagQueryTimeout      = 250 * time.Millisecond
	replicaLagQuery      = `SELECT EXTRACT(EPOCH FROM (now() - pg_last_xact_replay_timestamp()))`
)

// lagSeconds is the replica's replay lag in seconds (0 on a primary, where
// the timestamp is null), cached briefly so routing does not query per read.
func (p *pool) lagSeconds(ctx context.Context) (float64, error) {
	p.lagMu.Lock()
	if p.lagCheckedAt != (time.Time{}) && time.Since(p.lagCheckedAt) < lagCacheTTL {
		lag, err := p.lag, p.lagErr
		p.lagMu.Unlock()
		return lag, err
	}
	p.lagMu.Unlock()

	queryCtx, cancel := context.WithTimeout(ctx, lagQueryTimeout)
	defer cancel()
	var lag sql.NullFloat64
	err := p.inner.QueryRow(queryCtx, replicaLagQuery).Scan(&lag)
	p.lagMu.Lock()
	p.lagCheckedAt = time.Now()
	if err != nil {
		p.lagErr = err
	} else {
		p.lagErr = nil
		p.lag = lag.Float64
	}
	current, currentErr := p.lag, p.lagErr
	p.lagMu.Unlock()
	if err != nil {
		return current, currentErr
	}
	return lag.Float64, nil
}

// lagExceeded reports whether the replica's lag is past the configured max.
func (p *pool) lagExceeded(ctx context.Context, maxLag time.Duration) bool {
	if maxLag <= 0 {
		return false
	}
	lag, err := p.lagSeconds(ctx)
	return err != nil || time.Duration(lag*float64(time.Second)) > maxLag
}

// registerLagGauge exports ekartoteka.db.replica_lag per reader pool.
func (db *DB) registerLagGauge() (metric.Registration, error) {
	gauge, err := otel.GetMeterProvider().Meter(databaseMeterScope).
		Float64ObservableGauge(replicaLagMetric,
			metric.WithDescription("Seconds since the replica replayed its last transaction."),
			metric.WithUnit("s"))
	if err != nil {
		return nil, err
	}
	return otel.GetMeterProvider().Meter(databaseMeterScope).RegisterCallback(
		func(ctx context.Context, observer metric.Observer) error {
			for _, reader := range db.readers {
				if lag, err := reader.lagSeconds(ctx); err == nil {
					observer.ObserveFloat64(gauge, lag,
						metric.WithAttributes(attribute.String(poolNameAttr, reader.name)))
				}
			}
			return nil
		}, gauge)
}

const poolNameAttr = "db.client.connection.pool.name"
