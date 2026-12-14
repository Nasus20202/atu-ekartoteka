package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// The gRPC exporters take the endpoint as it is; the HTTP exporters add the
// `/v1/<signal>` path.

func newTraceExporter(ctx context.Context, endpoint string, useGRPC bool) (sdktrace.SpanExporter, error) {
	if useGRPC {
		return otlptracegrpc.New(ctx, otlptracegrpc.WithEndpointURL(endpoint))
	}
	return otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(signalURL(endpoint, "traces")))
}

func newMetricExporter(ctx context.Context, endpoint string, useGRPC bool) (sdkmetric.Exporter, error) {
	if useGRPC {
		return otlpmetricgrpc.New(ctx, otlpmetricgrpc.WithEndpointURL(endpoint))
	}
	return otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(signalURL(endpoint, "metrics")))
}

func newLogExporter(ctx context.Context, endpoint string, useGRPC bool) (sdklog.Exporter, error) {
	if useGRPC {
		return otlploggrpc.New(ctx, otlploggrpc.WithEndpointURL(endpoint))
	}
	return otlploghttp.New(ctx, otlploghttp.WithEndpointURL(signalURL(endpoint, "logs")))
}
