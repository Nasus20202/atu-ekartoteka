package dbtrace

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

// Names, units and attributes of the pool gauges.
const (
	metricConnectionCount = "db.client.connection.count"
	metricConnectionMax   = "db.client.connection.max"
	connectionUnit        = "{connection}"

	attrPoolName = "db.client.connection.pool.name"
	attrState    = "db.client.connection.state"
	stateUsed    = "used"
	stateIdle    = "idle"
)

// poolName is "host:port/database", as getPoolName built it.
func poolName(pool *pgxpool.Pool) string {
	config := pool.Config().ConnConfig
	return config.Host + ":" + strconv.Itoa(int(config.Port)) + "/" + config.Database
}

// RegisterPoolMetrics observes every pool (the writer and each reader) on the
// meter provider, or the global one when nil:
//
//   - db.client.connection.count by pool name and state: used (open
//     connections, including those being opened, minus idle) and idle;
//   - db.client.connection.max by pool name.
//
// Unregister the returned registration before closing the pools.
func RegisterPoolMetrics(provider metric.MeterProvider, pools []*pgxpool.Pool) (metric.Registration, error) {
	if provider == nil {
		provider = otel.GetMeterProvider()
	}
	meter := provider.Meter(ScopeName)
	count, err := meter.Int64ObservableUpDownCounter(metricConnectionCount,
		metric.WithDescription("The number of connections that are currently in state described by the state attribute."),
		metric.WithUnit(connectionUnit))
	if err != nil {
		return nil, err
	}
	maximum, err := meter.Int64ObservableUpDownCounter(metricConnectionMax,
		metric.WithDescription("The maximum number of open connections allowed."),
		metric.WithUnit(connectionUnit))
	if err != nil {
		return nil, err
	}

	names := make([]string, len(pools))
	for index, pool := range pools {
		names[index] = poolName(pool)
	}
	return meter.RegisterCallback(func(_ context.Context, observer metric.Observer) error {
		for index, pool := range pools {
			stat := pool.Stat()
			name := attribute.String(attrPoolName, names[index])
			idle := int64(stat.IdleConns())
			observer.ObserveInt64(count, int64(stat.TotalConns())-idle,
				metric.WithAttributes(attribute.String(attrState, stateUsed), name))
			observer.ObserveInt64(count, idle,
				metric.WithAttributes(attribute.String(attrState, stateIdle), name))
			observer.ObserveInt64(maximum, int64(stat.MaxConns()), metric.WithAttributes(name))
		}
		return nil
	}, count, maximum)
}
