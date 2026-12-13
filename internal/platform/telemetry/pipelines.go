package telemetry

import (
	"context"
	"errors"

	"go.opentelemetry.io/contrib/instrumentation/runtime"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// newPipelines creates the OTLP/HTTP (protobuf) exporters for
// `{endpoint}/v1/{traces,metrics,logs}`: spans in batches through the
// sanitizing exporter, metrics on the periodic reader, logs in batches.
func newPipelines(ctx context.Context, settings Settings, res *resource.Resource) (pipelines, error) {
	endpoint := settings.ExporterEndpoint
	traceExporter, err := otlptracehttp.New(ctx, otlptracehttp.WithEndpointURL(signalURL(endpoint, "traces")))
	if err != nil {
		return pipelines{}, err
	}
	metricExporter, err := otlpmetrichttp.New(ctx, otlpmetrichttp.WithEndpointURL(signalURL(endpoint, "metrics")))
	if err != nil {
		return pipelines{}, errors.Join(err, traceExporter.Shutdown(ctx))
	}
	logExporter, err := otlploghttp.New(ctx, otlploghttp.WithEndpointURL(signalURL(endpoint, "logs")))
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
