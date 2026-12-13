package dbtrace

import (
	"context"
	"strconv"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

type poolPoint struct {
	attributes attrs
	value      int64
}

func poolPoints(t *testing.T, metrics map[string]metricdata.Metrics, name string) []poolPoint {
	t.Helper()
	m, ok := metrics[name]
	if !ok {
		t.Fatalf("%s not exported", name)
	}
	sum := m.Data.(metricdata.Sum[int64])
	if sum.IsMonotonic {
		t.Errorf("%s is monotonic", name)
	}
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
	reader := useMetrics(t)
	opened := pool(t, 3)
	registration, err := RegisterPoolMetrics(nil, []*pgxpool.Pool{opened})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = registration.Unregister() }()

	held, err := opened.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := opened.Exec(context.Background(), "select 1"); err != nil {
		t.Fatal(err)
	}

	metrics := collect(t, reader)
	name := poolName(opened)
	config := opened.Config().ConnConfig
	if name != config.Host+":"+strconv.Itoa(int(config.Port))+"/"+config.Database {
		t.Errorf("pool name %q", name)
	}
	count := poolPoints(t, metrics, "db.client.connection.count")
	if v, ok := find(count, attrs{"db.client.connection.pool.name": name, "db.client.connection.state": "used"}); !ok || v != 1 {
		t.Errorf("used = %d (%v)", v, count)
	}
	if v, ok := find(count, attrs{"db.client.connection.pool.name": name, "db.client.connection.state": "idle"}); !ok || v != 1 {
		t.Errorf("idle = %d (%v)", v, count)
	}
	if v, ok := find(poolPoints(t, metrics, "db.client.connection.max"), attrs{"db.client.connection.pool.name": name}); !ok || v != 3 {
		t.Errorf("max = %d", v)
	}
	for _, metricName := range []string{"db.client.connection.count", "db.client.connection.max"} {
		if unit := metrics[metricName].Unit; unit != "{connection}" {
			t.Errorf("%s unit %q", metricName, unit)
		}
	}
	held.Release()
}
