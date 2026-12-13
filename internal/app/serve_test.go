package app

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func freePort(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	_ = listener.Close()
	return port
}

func TestServeRefusesWeakProductionSecret(t *testing.T) {
	cfg := config.Config{AppEnv: config.EnvProduction, AuthSecret: "short"}
	err := Serve(context.Background(), cfg)
	assert.NotNil(t, err, "production with a weak secret must be refused")
	cfg.AuthSecret = "a-long-enough-secret-for-production-0123456789"
	err = Serve(context.Background(), cfg)
	assert.NotNil(t, err, "production without a public URL must be refused")
}

func TestServeFailsWithoutDatabaseURL(t *testing.T) {
	err := Serve(context.Background(), config.Config{Port: freePort(t)})
	assert.NotNil(t, err, "a missing database URL must fail startup")
}

func TestServeRunsUntilCancelled(t *testing.T) {
	url := dbtest.New(t).URL
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	port := freePort(t)
	cfg := config.Config{DatabaseURL: url, Port: port}
	cfg.Pool.Max = 4

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, cfg) }()

	deadline := time.Now().Add(15 * time.Second)
	ready := false
	for time.Now().Before(deadline) {
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%s/api/health/readiness", port))
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				ready = true
				break
			}
		}
		select {
		case err := <-done:
			require.Fail(t, "server exited early: %v", err)
		default:
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !ready {
		select {
		case err := <-done:
			require.Fail(t, "server exited before readiness: %v", err)
		default:
		}
		cancel()
		require.Fail(t, "server never became ready")
	}

	cancel()
	select {
	case err := <-done:
		assert.NoError(t, err, "graceful shutdown = %v", err)
	case <-time.After(15 * time.Second):
		require.Fail(t, "server did not shut down after cancellation")
	}
}

func TestWarnIgnoredSettingsAndTelemetryShutdown(t *testing.T) {
	cfg := config.Config{}
	warnIgnoredSettings(cfg, zap.NewNop())
	cfg.Pool.Ignored = []config.IgnoredVariable{{Name: "DATABASE_POOL_MAX", Default: 10}}
	warnIgnoredSettings(cfg, zap.NewNop())

	telemetry, shutdown, err := startTelemetry(context.Background(), cfg)
	require.NoError(t, err)
	if telemetry.Shutdown == nil {
		// Disabled telemetry still returns a shutdown hook in this wiring.
		t.Log("telemetry shutdown hook is nil when disabled")
	}
	shutdown()
}

func TestServeFailsOnStartupMigrationAndBadPublicURL(t *testing.T) {
	// Migrations on startup against an unreachable database fail fast
	// (permanent-looking errors are not retried forever here because the
	// parse of the URL fails before any retry loop).
	cfg := config.Config{Port: freePort(t), RunMigrationsOnStartup: true, DatabaseURL: "://bad url"}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	err := Serve(ctx, cfg)
	assert.NotNil(t, err, "startup migrations with a bad URL must fail")

	// A production config whose public URL cannot be parsed fails while
	// the parts are built, after the database opens lazily.
	cfg = config.Config{
		Port: freePort(t), AppEnv: config.EnvProduction,
		AuthSecret: "a-long-enough-secret-for-production-0123456789", AuthURL: "://bad url",
		DatabaseURL: dbtest.New(t).URL,
	}
	err = Serve(context.Background(), cfg)
	assert.NotNil(t, err, "a bad public URL must fail Serve")
}
