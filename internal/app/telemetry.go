package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtrace"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	systemstore "github.com/nasus20202/atu-ekartoteka/internal/platform/system/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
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
		Protocol:             cfg.OTel.Protocol,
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
	browser, err := telemetry.NewBrowser(ctx, telemetry.Config{Settings: settings, Version: Version, Logger: logging.New("otel.browser")})
	if err != nil {
		return Telemetry{}, errors.Join(err, shutdown(ctx))
	}
	return Telemetry{
		HTTPMiddleware:  telemetry.HTTPMiddleware,
		DatabaseOptions: []database.Option{database.WithQueryTracer(dbtrace.QueryTracer)},
		TraceID:         telemetry.ActiveTraceID,
		Browser:         browser,
		Shutdown: func(ctx context.Context) error {
			return errors.Join(browser.Close(), shutdown(ctx))
		},
		enabled: true,
	}, nil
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

// Per address, the SPA's telemetry posts: a batch every few seconds per tab.
const (
	browserTelemetryPerMinute = 60
	browserTelemetryBurst     = 30
)

// registerBrowserTelemetry installs the endpoints the SPA posts its spans and
// web vitals to. Without telemetry they accept and drop the data (the SPA
// does not send then, as the page head does not announce them).
func registerBrowserTelemetry(r *httpx.Router, browser *telemetry.Browser) {
	traces, logs := telemetry.DiscardBrowser, telemetry.DiscardBrowser
	if browser != nil {
		traces, logs = browser.Traces, browser.Logs
	}
	r.Post(httpx.Public, telemetry.BrowserTracesPath, httpx.ReadOnly, httpx.RateLimit(browserTelemetryPerMinute, browserTelemetryBurst, ""), traces)
	r.Post(httpx.Public, telemetry.BrowserLogsPath, httpx.ReadOnly, httpx.RateLimit(browserTelemetryPerMinute, browserTelemetryBurst, ""), logs)
	const access = "Public endpoint, rate-limited per address. The body is an OTLP/HTTP protobuf export; " +
		"every record is validated and rebuilt from allowed fields under the server's own resource, " +
		"an export with an invalid record is refused whole, and nothing is forwarded when telemetry is off."
	errors := []string{httpx.CodeInvalid, httpx.CodeFailed}
	r.RegisterSchema(http.MethodPost, telemetry.BrowserTracesPath, httpx.RouteSchema{
		OperationID: "postBrowserTraces", Summary: "Send the SPA's page and API call spans",
		Description: access, SuccessStatus: http.StatusNoContent, ErrorCodes: errors,
	})
	r.RegisterSchema(http.MethodPost, telemetry.BrowserLogsPath, httpx.RouteSchema{
		OperationID: "postBrowserWebVitals", Summary: "Send the SPA's web vitals",
		Description: access, SuccessStatus: http.StatusNoContent, ErrorCodes: errors,
	})
}
