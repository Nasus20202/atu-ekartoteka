package telemetry

import (
	"context"
	"errors"

	"go.opentelemetry.io/contrib/bridges/otelzap"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// ScopeName is the instrumentation scope of the exported log records.
const ScopeName = "github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"

// Config configures Setup.
type Config struct {
	// Settings are the OpenTelemetry variables.
	Settings Settings
	// Version is the service.version resource attribute.
	Version string
	// Logger receives the start and shutdown lines (module "otel").
	Logger *zap.Logger
	// CountRows feeds ekartoteka.db.size; the gauge is skipped when nil.
	CountRows RowCounter
	// CountVotings feeds ekartoteka.voting.count; skipped when nil.
	CountVotings VotingCounter
	// MetricsLogger receives the count refresh failures; Logger when nil.
	MetricsLogger *zap.Logger
}

// Shutdown flushes and stops the exporters.
type Shutdown func(context.Context) error

// Setup starts the trace, metric and log pipelines when OTEL_EXPORTER_ENDPOINT
// is set and installs them as the global providers, so HTTPMiddleware,
// QueryTracer and the metric recorders start exporting. The log pipeline is
// attached to the application logger as an otelzap core. Without the
// endpoint it logs that telemetry is skipped and returns a no-op shutdown.
func Setup(ctx context.Context, cfg Config) (Shutdown, error) {
	settings := cfg.Settings
	logger := cfg.Logger
	if logger == nil {
		logger = zap.NewNop()
	}

	if !settings.Enabled() {
		logger.Info("OTEL_EXPORTER_ENDPOINT not set, skipping OpenTelemetry")
		return func(context.Context) error { return nil }, nil
	}
	endpoint := settings.ExporterEndpoint
	useGRPC, validProtocol := usesGRPC(settings.Protocol)
	if !validProtocol {
		logger.Warn("Unsupported OTEL_EXPORTER_OTLP_PROTOCOL, using http/protobuf", zap.String("protocol", settings.Protocol))
	}
	res := buildResource(ctx, cfg.Version, settings, logger)
	enableRuntimeOptIns()

	pipelines, err := newPipelines(ctx, settings, res, useGRPC)
	if err != nil {
		return nil, err
	}
	// The JS SDK's diag logger was not set, so export errors were silent.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(error) {}))
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, propagation.Baggage{},
	))
	otel.SetTracerProvider(pipelines.traces)
	otel.SetMeterProvider(pipelines.metrics)
	// The otelzap core exports application log records (already redacted by
	// the logging core) to the log pipeline; the returned shutdown detaches it.
	detachLogs := logging.AddCore(otelzap.NewCore(ScopeName, otelzap.WithLoggerProvider(pipelines.logs)))

	logger.Info("Initializing OpenTelemetry", zap.String("endpoint", endpoint), zap.String("protocol", protocolName(useGRPC)))
	if err := runtime.Start(runtime.WithMeterProvider(pipelines.metrics)); err != nil {
		logger.Error("Go runtime metrics not started", zap.Error(err))
	}
	stopGauges := registerGauges(ctx, cfg, pipelines.metrics, logger)
	logger.Info("OpenTelemetry initialized (traces, metrics, logs)")

	return func(ctx context.Context) error {
		detachLogs()
		stopGauges()
		err := pipelines.shutdown(ctx)
		if err != nil {
			logger.Error("Error shutting down OpenTelemetry SDK", zap.Error(err))
		} else {
			logger.Info("OpenTelemetry SDK shut down successfully")
		}
		return err
	}, nil
}

type pipelines struct {
	traces  *sdktrace.TracerProvider
	metrics *sdkmetric.MeterProvider
	logs    *sdklog.LoggerProvider
}

func (p pipelines) shutdown(ctx context.Context) error {
	return errors.Join(
		p.traces.Shutdown(ctx),
		p.metrics.Shutdown(ctx),
		p.logs.Shutdown(ctx),
	)
}
