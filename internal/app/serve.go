package app

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/cron"
	cronstore "github.com/nasus20202/atu-ekartoteka/internal/platform/cron/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/migrate"
)

const telemetryShutdownTimeout = 10 * time.Second

// Serve runs the server until the context is canceled. It refuses settings
// that are not fit for production before anything starts; then telemetry, so
// the logger and the database are instrumented, then the optional migrations,
// the scheduled jobs and the HTTP listener.
func Serve(ctx context.Context, cfg config.Config) error {
	if err := checkSessionSettings(cfg); err != nil {
		return err
	}
	telemetry, shutdownTelemetry, err := startTelemetry(ctx, cfg)
	if err != nil {
		return err
	}
	defer shutdownTelemetry()
	logger := logging.New("app.telemetry")
	warnIgnoredSettings(cfg, logging.New("config"))

	if cfg.RunMigrationsOnStartup {
		if err := migrate.RunWithRetry(ctx, cfg.DatabaseURL, logging.New("migrate")); err != nil {
			return err
		}
	}

	db, err := openDatabase(ctx, cfg, telemetry.DatabaseOptions...)
	if err != nil {
		return err
	}
	defer db.Close()
	stopDatabaseMetrics, err := startDatabaseMetrics(ctx, telemetry, db)
	if err != nil {
		return err
	}
	defer stopDatabaseMetrics()

	parts, err := buildParts(cfg, db, newShared())
	if err != nil {
		return err
	}
	router := NewRouter(cfg, db, parts, telemetry)

	scheduler, err := cron.NewScheduler(cronstore.OnWriter(db), logging.New("cron.scheduler"))
	if err != nil {
		return err
	}
	if err := cron.InitializeJobs(scheduler, parts.Jobs, logging.New("cron.init")); err != nil {
		return err
	}
	defer cron.StopJobs(scheduler, logging.New("cron.init"))

	logger.Info("Server initialization complete")
	return httpx.Serve(ctx, cfg.ListenAddress(), router, logging.New("server"), cfg.HTTPIdleTimeout)
}

// warnIgnoredSettings reports, once at start-up, each variable whose value
// was not usable and was replaced by its default.
func warnIgnoredSettings(cfg config.Config, logger *zap.Logger) {
	for _, ignored := range cfg.Pool.Ignored {
		logger.Warn("Invalid value ignored, using the default: expected a positive integer", zap.Any("variable", ignored.Name), zap.Any("default", ignored.Default))
	}
}

// startTelemetry sets telemetry up before any other line is logged. The
// returned function flushes the exporters.
func startTelemetry(ctx context.Context, cfg config.Config) (Telemetry, func(), error) {
	telemetry, err := setupTelemetry(ctx, cfg)
	if err != nil {
		return Telemetry{}, nil, err
	}
	shutdown := func() {
		if telemetry.Shutdown == nil {
			return
		}
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), telemetryShutdownTimeout)
		defer cancel()
		_ = telemetry.Shutdown(shutdownCtx)
	}
	return telemetry, shutdown, nil
}

func openDatabase(ctx context.Context, cfg config.Config, opts ...database.Option) (*database.DB, error) {
	return database.Open(ctx, database.Config{
		URL:                 cfg.DatabaseURL,
		ReplicaURLs:         cfg.DatabaseReplicaURLs,
		MaxConns:            cfg.Pool.Max,
		ConnectionTimeoutMS: cfg.Pool.ConnectionTimeoutMS,
		MaxReplicaLag:       cfg.DatabaseMaxReplicaLag,
		Logger:              logging.New("database"),
	}, opts...)
}
