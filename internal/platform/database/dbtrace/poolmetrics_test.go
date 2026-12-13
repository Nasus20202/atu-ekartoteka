package dbtrace

import (
	"context"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type poolPoint struct {
	attributes attrs
	value      int64
}

func poolPoints(t *testing.T, metrics map[string]metricdata.Metrics, name string) []poolPoint {
	t.Helper()
	m, ok := metrics[name]
	require.True(t, ok, "%s not exported", name)
	sum := m.Data.(metricdata.Sum[int64])
	assert.False(t, sum.IsMonotonic, "%s is monotonic", name)
	var out []poolPoint
	for _, dp := range sum.DataPoints {
		out = append(out, poolPoint{attributeMap(dp.Attributes), dp.Value})
	}
	return out
}

func find(points []poolPoint, want attrs) (int64, bool) {
	for _, p := range points {
		if len(p.attributes) != len(want) {
			continue
		}
		matches := true
		for k, v := range want {
			matches = matches && p.attributes[k] == v
		}
		if matches {
			return p.value, true
		}
	}
	return 0, false
}

func TestPoolMetrics(t *testing.T) {
	t.Parallel()
	reader := useMetrics(t)
	opened := pool(t, 3)
	registration, err := RegisterPoolMetrics(nil, []*pgxpool.Pool{opened})
	require.NoError(t, err)
	defer func() { _ = registration.Unregister() }()

	held, err := opened.Acquire(context.Background())
	require.NoError(t, err)
	_, err = opened.Exec(context.Background(), "select 1")
	require.NoError(t, err)

	metrics := collect(t, reader)
	name := poolName(opened)
	config := opened.Config().ConnConfig
	assert.Equal(t, config.Host+":"+strconv.Itoa(int(config.Port))+"/"+config.Database, name, "pool name %q", name)
	count := poolPoints(t, metrics, "db.client.connection.count")
	v, ok := find(count, attrs{"db.client.connection.pool.name": name, "db.client.connection.state": "used"})
	assert.True(t, ok, "used = %d (%v)", v, count)
	assert.Equal(t, int64(1), v, "used = %d (%v)", v, count)
	v, ok = find(count, attrs{"db.client.connection.pool.name": name, "db.client.connection.state": "idle"})
	assert.True(t, ok, "idle = %d (%v)", v, count)
	assert.Equal(t, int64(1), v, "idle = %d (%v)", v, count)
	v, ok = find(poolPoints(t, metrics, "db.client.connection.max"), attrs{"db.client.connection.pool.name": name})
	assert.True(t, ok, "max = %d", v)
	assert.Equal(t, int64(3), v, "max = %d", v)
	for _, metricName := range []string{"db.client.connection.count", "db.client.connection.max"} {
		unit := metrics[metricName].Unit
		assert.Equal(t, "{connection}", unit, "%s unit %q", metricName, unit)
	}
	held.Release()
}
