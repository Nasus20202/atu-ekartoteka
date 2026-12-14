package telemetry

import (
	"context"
	"errors"

	"go.opentelemetry.io/contrib/instrumentation/runtime"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// newPipelines creates the OTLP exporters for the endpoint, over gRPC or
// HTTP/protobuf: spans in batches through the sanitizing exporter, metrics on
// the periodic reader, logs in batches.
func newPipelines(ctx context.Context, settings Settings, res *resource.Resource, useGRPC bool) (pipelines, error) {
	endpoint := settings.ExporterEndpoint
	traceExporter, err := newTraceExporter(ctx, endpoint, useGRPC)
	if err != nil {
		return pipelines{}, err
	}
	metricExporter, err := newMetricExporter(ctx, endpoint, useGRPC)
	if err != nil {
		return pipelines{}, errors.Join(err, traceExporter.Shutdown(ctx))
	}
	logExporter, err := newLogExporter(ctx, endpoint, useGRPC)
	if err != nil {
		return pipelines{}, errors.Join(err, traceExporter.Shutdown(ctx), metricExporter.Shutdown(ctx))
	}

	interval, timeout := metricExportOptions(settings.MetricExportInterval)
	return pipelines{
		traces: sdktrace.NewTracerProvider(
			sdktrace.WithResource(res),
			sdktrace.WithBatcher(NewSanitizingExporter(traceExporter)),
		),
		metrics: sdkmetric.NewMeterProvider(
			sdkmetric.WithResource(res),
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(metricExporter,
				sdkmetric.WithInterval(interval),
				sdkmetric.WithTimeout(timeout),
				// go.schedule.duration: how long runnable goroutines wait
				// for a thread, the Go counterpart of the event loop delay.
				sdkmetric.WithProducer(runtime.NewProducer()),
			)),
		),
		logs: sdklog.NewLoggerProvider(
			sdklog.WithResource(res),
			sdklog.WithProcessor(sdklog.NewBatchProcessor(logExporter)),
		),
	}, nil
}
