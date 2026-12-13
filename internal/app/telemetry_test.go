package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"fmt"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

const (
	serverKind = 2
	waitLimit  = 10 * time.Second
	failedMsg  = "Failed login attempt: incorrect password"
)

var traceIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// The server wired through internal/app exports to an OTLP receiver: server
// spans named by the route, SQL spans under them, and logs written with the
// request context through the redacting handler carry the request's trace.
func TestTelemetryThroughTheServer(t *testing.T) {
	logtest.Start(t)
	receiver := newOTLPReceiver(t)
	db := dbtest.New(t)
	cfg := config.FromEnv(func(key string) string {
		return map[string]string{
			"DATABASE_URL":                db.URL,
			"WEB_DIR":                     t.TempDir(),
			"OTEL_EXPORTER_ENDPOINT":      receiver.server.URL,
			"OTEL_METRIC_EXPORT_INTERVAL": "200",
		}[key]
	})

	wired, shutdown, err := startTelemetry(context.Background(), cfg)
	require.NoError(t, err)
	pools, err := openDatabase(context.Background(), cfg, wired.DatabaseOptions...)
	require.NoError(t, err)
	defer pools.Close()
	stopMetrics, err := startDatabaseMetrics(context.Background(), wired, pools)
	require.NoError(t, err)

	parts, err := buildParts(cfg, pools, newShared())
	require.NoError(t, err)
	logger := logging.New("auth.providers")
	parts.Register = func(r *httpx.Router) {
		r.Get(httpx.Public, "/api/test/failed-login", func(c *gin.Context) {
			logging.FromContext(c.Request.Context(), logger).Warn(failedMsg, zap.String("user_id", "user-1"), zap.String("email", "canary@example.com"))
			c.Writer.WriteHeader(http.StatusNoContent)
		})
	}
	server := httptest.NewServer(NewRouter(cfg, pools, parts, wired))
	defer server.Close()

	paths := []string{
		"/login", "/api/setup/check", "/api/test/failed-login", "/api/health/readiness",
		"/admin/apartments/cmiqi2top0006x0ko1234abcd", "/no-such-page/12345", "/api/no-such/12345",
		"/api/setup/check?next=/api/health",
	}
	// Redirects are not followed: the guarded page answers 307 to /login, and
	// following it would add a /login request of its own.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, path := range paths {
		response, err := client.Get(server.URL + path)
		require.NoError(t, err)
		_ = response.Body.Close()
	}
	waitForPoolMetrics(t, receiver)
	stopMetrics()
	shutdown()

	spans, logs, _ := receiver.snapshot()
	failed := findSpan(spans, "GET /api/test/failed-login")
	setup := findSpan(spans, "GET /api/setup/check")
	require.NotNil(t, failed, "server spans missing: %v", spanNames(spans))
	require.NotNil(t, setup, "server spans missing: %v", spanNames(spans))
	for _, span := range []*receivedSpan{failed, setup} {
		assert.Equal(t, int32(serverKind), span.kind, "server span %+v", *span)
		assert.Equal(t, telemetry.HTTPScopeName, span.scope, "server span %+v", *span)
		assert.True(t, traceIDPattern.MatchString(span.traceID), "server span %+v", *span)
	}
	assert.Equal(t, "/api/setup/check", setup.attributes["http.route"], "route %q", setup.attributes["http.route"])
	assertOnlyAPISpans(t, spans)
	for _, span := range spans {
		assert.NotEqual(t, "GET /api/health/readiness", span.name, "readiness traced: %+v", span)
		assert.NotEqual(t, `SELECT "id" FROM "User" LIMIT 1`, span.attributes["db.query.text"], "readiness traced: %+v", span)
	}
	for _, span := range spans {
		assert.False(t, span.attributes["db.system.name"] == "postgresql" && span.parentSpanID == "", "SQL span without a request (gauge refresh?): %+v", span)
	}
	assert.True(t, hasPostgresChild(spans, setup), "no postgres span under the setup check: %v", spanNames(spans))

	assertLogInTrace(t, logs, spans, failedMsg, "WARN")
	assertLogInTrace(t, logs, spans, "Checked if admin user exists", "INFO")
}

// Only the API is traced: pages (known or not) get no server span, an
// unknown API path is named after its normalised path, and a query that
// names the health probe does not hide the request.
func assertOnlyAPISpans(t *testing.T, spans []receivedSpan) {
	t.Helper()
	for _, span := range spans {
		if span.scope == telemetry.HTTPScopeName {
			assert.True(t, strings.HasPrefix(span.name, "GET /api/"), "page traced: %s", span.name)
		}
	}
	unknown := findSpan(spans, "GET /api/no-such/*")
	assert.NotNil(t, unknown, "unknown API path span: %v", spanNames(spans))
	if unknown != nil {
		_, ok := unknown.attributes["http.route"]
		assert.False(t, ok, "unknown path has a route: %v", unknown.attributes)
	}
	setups := map[string]bool{}
	for _, span := range spans {
		if span.name == "GET /api/setup/check" {
			setups[span.spanID] = true
		}
	}
	assert.Len(t, setups, 2, "setup spans: %d (the one with ?next=/api/health must be traced)", len(setups))
}

func waitForPoolMetrics(t *testing.T, receiver *otlpReceiver) {
	t.Helper()
	deadline := time.Now().Add(waitLimit)
	for time.Now().Before(deadline) {
		_, _, metrics := receiver.snapshot()
		if metrics["db.client.connection.count"] > 0 && metrics["db.client.connection.max"] > 0 &&
			metrics["ekartoteka.db.size"] > 0 &&
			metrics["ekartoteka.voting.count"] > 0 && metrics["http.server.request.duration"] > 0 {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	_, _, metrics := receiver.snapshot()
	require.Fail(t, fmt.Sprintf("metrics not exported: %v", metrics))
}

func findSpan(spans []receivedSpan, name string) *receivedSpan {
	for index := range spans {
		if spans[index].name == name {
			return &spans[index]
		}
	}
	return nil
}

func spanNames(spans []receivedSpan) []string {
	names := make([]string, 0, len(spans))
	for _, span := range spans {
		names = append(names, span.name)
	}
	return names
}

func hasPostgresChild(spans []receivedSpan, parent *receivedSpan) bool {
	for _, span := range spans {
		if span.attributes["db.system.name"] == "postgresql" && span.parentSpanID == parent.spanID && span.traceID == parent.traceID {
			return true
		}
	}
	return false
}

func assertLogInTrace(t *testing.T, logs []receivedLog, spans []receivedSpan, body, severity string) {
	t.Helper()
	for _, record := range logs {
		if record.body != body {
			continue
		}
		assert.Equal(t, map[string]string{"WARN": "warn", "INFO": "info"}[severity], record.severity, "%s: severity %q", body, record.severity)
		assert.False(t, body == failedMsg && (record.attributes["user_id"] != "user-1" || record.attributes["email"] != "[redacted]"), "%s: attributes %v", body, record.attributes)
		for _, span := range spans {
			if span.kind == serverKind && span.traceID == record.traceID {
				return
			}
		}
		assert.Fail(t, fmt.Sprintf("%s: trace %q has no server span", body, record.traceID))
		return
	}
	assert.Fail(t, fmt.Sprintf("no log %q", body))
}
