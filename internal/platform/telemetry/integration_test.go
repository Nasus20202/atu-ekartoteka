package telemetry

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtrace"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

// The mock collector of the E2E suite (pnpm mocks). The test is skipped when
// it is not running.
const defaultMockOTLP = "http://localhost:4010/otlp"

func mockEndpoint(t *testing.T) string {
	t.Helper()
	endpoint := os.Getenv("TELEMETRY_TEST_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = defaultMockOTLP
	}
	client := http.Client{Timeout: time.Second}
	response, err := client.Get(endpoint + "/captured/traces")
	if err != nil {
		t.Skipf("mock collector not reachable at %s: %v", endpoint, err)
	}
	_ = response.Body.Close()
	return endpoint
}

// TestExportToTheMockCollector runs a server with the middleware, a real pgx
// connection with the query tracer, the otelzap core and a few metrics, then
// checks the mock's captures the way the Playwright specs do.
func TestExportToTheMockCollector(t *testing.T) {
	endpoint := mockEndpoint(t)
	ctx := context.Background()
	logger, _ := bufferLogger()
	runID := fmt.Sprintf("%d", time.Now().UnixNano())
	previousTracer, previousMeter := otel.GetTracerProvider(), otel.GetMeterProvider()
	t.Cleanup(func() {
		otel.SetTracerProvider(previousTracer)
		otel.SetMeterProvider(previousMeter)
	})

	shutdown, err := Setup(ctx, Config{
		Settings: Settings{
			ExporterEndpoint:     endpoint,
			MetricExportInterval: "2000",
			ResourceAttributes:   runIDAttribute + "=" + runID,
			K8sNamespace:         "e2e",
		},
		Version: "test",
		Logger:  logger,
		CountRows: func(context.Context, string) (int64, error) {
			return 1, nil
		},
		CountVotings: func(context.Context) (map[string]int64, error) {
			return map[string]int64{"ACTIVE": 1}, nil
		},
	})
	require.NoError(t, err)
	conn := connectTraced(t)
	appLogger := logging.New("auth.providers")
	auth := NewAuthMetrics(nil, nil)
	userID := "user-" + runID

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(HTTPMiddleware())
	engine.GET("/login", func(c *gin.Context) {
		r := c.Request
		var one int
		err := conn.QueryRow(r.Context(), "select 1").Scan(&one)
		assert.NoError(t, err)
		logging.FromContext(r.Context(), appLogger).Warn("Failed login attempt: incorrect password", zap.String("user_id", userID))
		auth.RecordLogin(r.Context(), ProviderCredentials, AuthFailure, ReasonInvalidCredentials)
	})
	engine.GET("/api/health/readiness", func(c *gin.Context) {
		_, _ = conn.Exec(c.Request.Context(), "select 2")
		_, _ = c.Writer.Write([]byte(`{"status":"ready"}`))
	})
	server := httptest.NewServer(engine)
	defer server.Close()

	for _, path := range []string{"/api/health/readiness", "/login"} {
		response, err := http.Get(server.URL + path)
		require.NoError(t, err)
		_ = response.Body.Close()
	}
	started := time.Now()
	waitForMetrics(t, endpoint, runID, started)
	err = shutdown(ctx)
	require.NoError(t, err)

	checkTraces(t, endpoint, runID)
	checkLogs(t, endpoint, runID, userID)
	checkMetrics(t, endpoint, runID)
}

// waitForMetrics waits for a periodic push, which must arrive within the
// 2 s interval (with generous room for the export itself under load).
func waitForMetrics(t *testing.T, endpoint, runID string, started time.Time) {
	t.Helper()
	deadline := started.Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if hasPoint(capturedMetrics(t, endpoint, runID), "ekartoteka.auth.login",
			attrs{"provider": "credentials", "result": "failure", "reason": "invalid_credentials"}) {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	require.Fail(t, "no periodic metric export within the 2 s interval")
}

func fetchCaptured(t *testing.T, endpoint, signal string, into any) {
	t.Helper()
	response, err := http.Get(endpoint + "/captured/" + signal)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	err = json.NewDecoder(response.Body).Decode(into)
	require.NoError(t, err)
}

// connectTraced opens a connection with the SQL tracer on a throwaway database.
func connectTraced(t *testing.T) *pgx.Conn {
	t.Helper()
	config, err := pgx.ParseConfig(dbtest.Shared(t).URL)
	require.NoError(t, err)
	config.Tracer = dbtrace.QueryTracer("writer")
	conn, err := pgx.ConnectConfig(context.Background(), config)
	require.NoError(t, err)
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}
