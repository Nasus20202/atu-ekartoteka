package database

import (
	"context"
	"os"
	"testing"

	"go.opentelemetry.io/otel"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
)

func TestConnectAndOpenSQL(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	conn, err := Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	var one int
	if err := conn.QueryRow(ctx, "SELECT 1").Scan(&one); err != nil || one != 1 {
		t.Errorf("connected query = %d %v", one, err)
	}
	_ = conn.Close(ctx)

	if _, err := Connect(ctx, ""); err == nil {
		t.Error("empty URL must fail")
	}
	if _, err := Connect(ctx, "://bad url"); err == nil {
		t.Error("unparseable URL must fail")
	}
	if _, err := Connect(ctx, "postgresql://127.0.0.1:1/nope"); err == nil {
		t.Error("unreachable database must fail")
	}

	handle, err := OpenSQL(url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = handle.Close() }()
	if _, err := OpenSQL(""); err == nil {
		t.Error("empty URL must fail OpenSQL")
	}
	if _, err := OpenSQL("://bad url"); err == nil {
		t.Error("unparseable URL must fail OpenSQL")
	}

	// A failed QueryRow surfaces its error through Scan.
	db, _ := openTestDB(t)
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	var value int
	if err := db.Writer().QueryRow(cancelled, "SELECT 1").Scan(&value); err == nil {
		t.Error("cancelled QueryRow must fail on Scan")
	}
}

func TestRegisterLagGaugeCallback(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	reader := sdkmetric.NewManualReader()
	previous := otel.GetMeterProvider()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	defer otel.SetMeterProvider(previous)

	db, err := Open(context.Background(), Config{URL: url, ReplicaURLs: []string{url}})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var rm metricdata.ResourceMetrics
	if err := reader.Collect(context.Background(), &rm); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, scope := range rm.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name == replicaLagMetric {
				found = true
			}
		}
	}
	if !found {
		t.Errorf("lag gauge metric not exported: %+v", rm.ScopeMetrics)
	}
}
