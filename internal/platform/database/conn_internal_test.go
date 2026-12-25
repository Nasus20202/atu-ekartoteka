package database

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbcontainer"
)

func TestConnectAndOpenSQL(t *testing.T) {
	t.Parallel()
	url, err := dbcontainer.URL(context.Background())
	require.NoError(t, err)
	ctx := context.Background()
	conn, err := Connect(ctx, url)
	require.NoError(t, err)
	var one int
	err = conn.QueryRow(ctx, "SELECT 1").Scan(&one)
	require.NoError(t, err, "connected query = %d %v", one, err)
	assert.Equal(t, 1, one, "connected query = %d %v", one, err)
	_ = conn.Close(ctx)

	_, err = Connect(ctx, "")
	require.Error(t, err, "empty URL must fail")
	_, err = Connect(ctx, "://bad url")
	require.Error(t, err, "unparseable URL must fail")
	_, err = Connect(ctx, "postgresql://127.0.0.1:1/nope")
	require.Error(t, err, "unreachable database must fail")

	handle, err := OpenSQL(url)
	require.NoError(t, err)
	defer func() { _ = handle.Close() }()
	_, err = OpenSQL("")
	require.Error(t, err, "empty URL must fail OpenSQL")
	_, err = OpenSQL("://bad url")
	require.Error(t, err, "unparseable URL must fail OpenSQL")

	// A failed QueryRow surfaces its error through Scan.
	db, _ := openTestDB(t)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	var value int
	err = db.Writer().QueryRow(cancelled, "SELECT 1").Scan(&value)
	require.Error(t, err, "cancelled QueryRow must fail on Scan")
}

func TestRegisterLagGaugeCallback(t *testing.T) {
	t.Parallel()
	url, err := dbcontainer.URL(context.Background())
	require.NoError(t, err)
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	defer otel.SetMeterProvider(previous)

	db, err := Open(context.Background(), Config{URL: url, ReplicaURLs: []string{url}})
	require.NoError(t, err)
	defer db.Close()
	var rm metricdata.ResourceMetrics
	err = reader.Collect(context.Background(), &rm)
	require.NoError(t, err)
	found := false
	for _, scope := range rm.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name == replicaLagMetric {
				found = true
			}
		}
	}
	assert.True(t, found, "lag gauge metric not exported: %+v", rm.ScopeMetrics)
}
