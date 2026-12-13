package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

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
	if err != nil {
		t.Fatal(err)
	}
	pools, err := openDatabase(context.Background(), cfg, wired.DatabaseOptions...)
	if err != nil {
		t.Fatal(err)
	}
	defer pools.Close()
	stopMetrics, err := startDatabaseMetrics(context.Background(), wired, pools)
	if err != nil {
		t.Fatal(err)
	}

	parts, err := buildParts(cfg, pools, newShared())
	if err != nil {
		t.Fatal(err)
	}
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
		"/admin/apartments/cmiqi2top0006x0ko1234abcd", "/no-such-page/12345", "/login?callbackUrl=/api/health",
	}
	// Redirects are not followed: the guarded page answers 307 to /login, and
	// following it would add a /login request of its own.
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, path := range paths {
		response, err := client.Get(server.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		_ = response.Body.Close()
	}
	waitForPoolMetrics(t, receiver)
	stopMetrics()
	shutdown()

	spans, logs, _ := receiver.snapshot()
	login := findSpan(spans, "GET /login")
	setup := findSpan(spans, "GET /api/setup/check")
	if login == nil || setup == nil {
		t.Fatalf("server spans missing: %v", spanNames(spans))
	}
	for _, span := range []*receivedSpan{login, setup} {
		if span.kind != serverKind || span.scope != telemetry.HTTPScopeName || !traceIDPattern.MatchString(span.traceID) {
			t.Errorf("server span %+v", *span)
		}
	}
	if login.attributes["http.route"] != "/login" || setup.attributes["http.route"] != "/api/setup/check" {
		t.Errorf("routes %q %q", login.attributes["http.route"], setup.attributes["http.route"])
	}
	assertPageSpans(t, spans)
	for _, span := range spans {
		if span.name == "GET /api/health/readiness" || span.attributes["db.query.text"] == `SELECT "id" FROM "User" LIMIT 1` {
			t.Errorf("readiness traced: %+v", span)
		}
	}
	for _, span := range spans {
		if span.attributes["db.system.name"] == "postgresql" && span.parentSpanID == "" {
			t.Errorf("SQL span without a request (gauge refresh?): %+v", span)
		}
	}
	if !hasPostgresChild(spans, setup) {
		t.Errorf("no postgres span under the setup check: %v", spanNames(spans))
	}

	assertLogInTrace(t, logs, spans, failedMsg, "WARN")
	assertLogInTrace(t, logs, spans, "Checked if admin user exists", "INFO")
}

// Pages are named after their routes.json pattern, unknown paths after the
// normalised path; a query naming the health probe is still traced.
func assertPageSpans(t *testing.T, spans []receivedSpan) {
	t.Helper()
	page := findSpan(spans, "GET /admin/apartments/:hoaId")
	if page == nil || page.attributes["http.route"] != "/admin/apartments/:hoaId" {
		t.Errorf("page span: %v", spanNames(spans))
	}
	unknown := findSpan(spans, "GET /no-such-page/*")
	if unknown == nil {
		t.Errorf("unknown path span: %v", spanNames(spans))
	} else if _, ok := unknown.attributes["http.route"]; ok {
		t.Errorf("unknown path has a route: %v", unknown.attributes)
	}
	// Two /login requests: the plain one and the one whose query names the probe.
	logins := map[string]bool{}
	for _, span := range spans {
		if span.name == "GET /login" {
			logins[span.spanID] = true
		}
	}
	if len(logins) != 2 {
		t.Errorf("GET /login spans: %d (the one with ?callbackUrl=/api/health must be traced)", len(logins))
	}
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
	t.Fatalf("metrics not exported: %v", metrics)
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
		if record.severity != map[string]string{"WARN": "warn", "INFO": "info"}[severity] {
			t.Errorf("%s: severity %q", body, record.severity)
		}
		if body == failedMsg && (record.attributes["user_id"] != "user-1" || record.attributes["email"] != "[redacted]") {
			t.Errorf("%s: attributes %v", body, record.attributes)
		}
		for _, span := range spans {
			if span.kind == serverKind && span.traceID == record.traceID {
				return
			}
		}
		t.Errorf("%s: trace %q has no server span", body, record.traceID)
		return
	}
	t.Errorf("no log %q", body)
}
