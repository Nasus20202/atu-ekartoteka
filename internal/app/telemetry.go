package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtrace"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	systemstore "github.com/nasus20202/atu-ekartoteka/internal/platform/system/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
)

// Version is the service.version resource attribute. The release build sets
// it with -ldflags "-X github.com/nasus20202/atu-ekartoteka/internal/app.Version=...";
// `make build` stamps it from package.json, the single version source the
// release workflow bumps.
var Version = "dev"

// telemetrySettings maps the configuration to the telemetry settings.
func telemetrySettings(cfg config.Config) telemetry.Settings {
	return telemetry.Settings{
		ExporterEndpoint:     cfg.OTel.ExporterEndpoint,
		ServiceName:          cfg.OTel.ServiceName,
		MetricExportInterval: cfg.OTel.MetricExportInterval,
		ResourceAttributes:   cfg.OTel.ResourceAttributes,
		K8sNamespace:         cfg.OTel.K8sNamespace,
		K8sPodName:           cfg.OTel.K8sPodName,
	}
}

// setupTelemetry starts the exporters (or logs that telemetry is skipped) and
// returns what the server installs: the HTTP middleware, the SQL tracer
// and the trace ID of failed requests. Setup attaches the otelzap core to
// the logger. The database gauges need the pools and start in
// startDatabaseMetrics.
func setupTelemetry(ctx context.Context, cfg config.Config) (Telemetry, error) {
	settings := telemetrySettings(cfg)
	shutdown, err := telemetry.Setup(ctx, telemetry.Config{
		Settings: settings,
		Version:  Version,
		Logger:   logging.New("otel"),
	})
	if err != nil {
		return Telemetry{}, err
	}
	if !settings.Enabled() {
		return Telemetry{Shutdown: shutdown}, nil
	}
	return Telemetry{
		HTTPMiddleware:  httpMiddleware,
		DatabaseOptions: []database.Option{database.WithQueryTracer(dbtrace.QueryTracer)},
		TraceID:         telemetry.ActiveTraceID,
		Shutdown:        shutdown,
		enabled:         true,
	}, nil
}

// routePattern names page requests after their routes.json pattern; API
// routes are named from Gin's matched full path instead.
func routePattern(shell *webshell.Shell) func(*http.Request) string {
	return shell.Pattern
}

func httpMiddleware(routePattern func(*http.Request) string) gin.HandlerFunc {
	return telemetry.HTTPMiddleware(telemetry.WithRoutePattern(routePattern))
}

// startDatabaseMetrics registers the pool metrics and the two database
// gauges, read from the replicas, and returns the function that stops them.
func startDatabaseMetrics(ctx context.Context, t Telemetry, db *database.DB) (stop func(), err error) {
	if !t.enabled {
		return func() {}, nil
	}
	registration, err := dbtrace.RegisterPoolMetrics(nil, db.Pools())
	if err != nil {
		return nil, err
	}
	counts := systemstore.NewCounts(db)
	logger := logging.New("otel")
	stopRows, err := telemetry.RegisterDatabaseMetrics(ctx, nil, counts.CountRows, logger)
	if err != nil {
		return nil, errors.Join(err, registration.Unregister())
	}
	stopVotings, err := telemetry.RegisterVotingCountMetrics(ctx, nil, counts.CountVotingsByStatus, logger)
	if err != nil {
		stopRows()
		return nil, errors.Join(err, registration.Unregister())
	}
	logger.Info("Database metrics registered")
	return func() {
		stopVotings()
		stopRows()
		_ = registration.Unregister()
	}, nil
}
