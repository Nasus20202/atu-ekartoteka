package telemetry

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testServiceName = "atu-ekartoteka"

// checkTraces mirrors opentelemetry-traces.spec.ts.
func checkTraces(t *testing.T, endpoint, runID string) {
	t.Helper()
	spans := capturedSpans(t, endpoint, runID)

	var login *capturedSpan
	for i, span := range spans {
		if span.scope == HTTPScopeName && span.name == "GET /api/auth/session" && span.serviceName == testServiceName {
			login = &spans[i]
		}
		assert.False(t, span.scope == HTTPScopeName && strings.Contains(span.name, "/api/health/readiness"), "readiness traced: %v", span)
		assert.NotEqual(t, "select 2", span.attributes["db.query.text"], "readiness query traced: %v", span)
	}
	require.NotNil(t, login, "no GET /api/auth/session server span among %d spans", len(spans))
	assert.Equal(t, serverSpanKind, login.kind, "login span %+v", *login)
	assert.True(t, traceIDPattern.MatchString(login.traceID), "login span %+v", *login)
	assert.Equal(t, "/api/auth/session", login.attributes["http.route"], "login attributes %v", login.attributes)
	assert.Equal(t, "GET", login.attributes["http.request.method"], "login attributes %v", login.attributes)
	assert.Equal(t, "test", login.resource["service.version"], "resource %v", login.resource)
	assert.Equal(t, "e2e", login.resource["k8s.namespace.name"], "resource %v", login.resource)

	found := false
	for _, query := range spans {
		system := query.attributes["db.system.name"]
		if system == "" {
			system = query.attributes["db.system"]
		}
		if system != "postgresql" {
			continue
		}
		for _, parent := range spans {
			if parent.spanID == query.parentSpanID && parent.traceID == query.traceID && parent.kind == serverSpanKind {
				found = traceIDPattern.MatchString(query.traceID)
			}
		}
	}
	assert.True(t, found, "no postgres span whose parent is a SERVER span in the same trace")
}

// checkLogs mirrors the failed login case of opentelemetry-logs.spec.ts.
func checkLogs(t *testing.T, endpoint, runID, userID string) {
	t.Helper()
	var log *capturedLog
	logs := capturedLogs(t, endpoint, runID)
	for i, candidate := range logs {
		if candidate.body == "Failed login attempt: incorrect password" && candidate.attributes["user_id"] == userID {
			log = &logs[i]
		}
	}
	require.NotNil(t, log, "no failed login log among %d records", len(logs))
	assert.Equal(t, "WARN", log.severity, "log %+v", *log)
	assert.Equal(t, testServiceName, log.serviceName, "log %+v", *log)
	assert.True(t, traceIDPattern.MatchString(log.traceID), "log %+v", *log)
	assert.Equal(t, "auth.providers", log.scope, "scope %q attributes %v", log.scope, log.attributes)
	assert.Equal(t, userID, log.attributes["user_id"], "scope %q attributes %v", log.scope, log.attributes)
	for _, span := range capturedSpans(t, endpoint, runID) {
		if span.traceID == log.traceID && span.kind == serverSpanKind {
			return
		}
	}
	assert.Fail(t, "no SERVER span in the trace of the log")
}

// checkMetrics mirrors the matching of the metrics specs.
func checkMetrics(t *testing.T, endpoint, runID string) {
	t.Helper()
	metrics := capturedMetrics(t, endpoint, runID)
	expected := []struct {
		name  string
		attrs attrs
	}{
		{"ekartoteka.auth.login", attrs{"provider": "credentials", "result": "failure", "reason": "invalid_credentials"}},
		{"ekartoteka.db.size", attrs{"table": "user"}},
		{"ekartoteka.voting.count", attrs{"status": "active"}},
	}
	for _, e := range expected {
		assert.True(t, hasPoint(metrics, e.name, e.attrs), "missing %s %v", e.name, e.attrs)
	}
	for _, table := range TrackedTables {
		assert.True(t, hasPoint(metrics, "ekartoteka.db.size", attrs{"table": table}), "db.size has no %s", table)
	}
	for _, status := range []string{"draft", "active", "closed", "archived"} {
		found := false
		for _, p := range metrics["ekartoteka.voting.count"] {
			found = found || p.attributes["status"] == status
		}
		assert.True(t, found, "voting.count has no %s", status)
	}
	assert.NotEmpty(t, metrics["http.server.request.duration"], "no http.server.request.duration")
	assert.True(t, hasRuntimeMetric(metrics), "no Go runtime metric")
	for _, name := range []string{
		"go.memory.used", "go.goroutine.count", "go.memory.gc.goal", "go.schedule.duration",
		"go.memory.gc.cycles", "go.memory.gc.pause.duration",
	} {
		assert.NotEmpty(t, metrics[name], "runtime metric %s missing (dashboard)", name)
	}
	routed := false
	for _, p := range metrics["http.server.request.duration"] {
		routed = routed || p.attributes["http.route"] == "/api/auth/session"
	}
	assert.True(t, routed, "http.server.request.duration has no http.route=/login (dashboard groups by it)")
}

func hasRuntimeMetric(metrics map[string][]point) bool {
	for name := range metrics {
		if strings.HasPrefix(name, "go.") {
			return true
		}
	}
	return false
}
