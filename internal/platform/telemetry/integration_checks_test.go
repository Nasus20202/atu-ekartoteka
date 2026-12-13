package telemetry

import (
	"strings"
	"testing"
)

const testServiceName = "atu-ekartoteka"

// checkTraces mirrors opentelemetry-traces.spec.ts.
func checkTraces(t *testing.T, endpoint, runID string) {
	t.Helper()
	spans := capturedSpans(t, endpoint, runID)

	var login *capturedSpan
	for i, span := range spans {
		if span.scope == HTTPScopeName && span.name == "GET /login" && span.serviceName == testServiceName {
			login = &spans[i]
		}
		if span.scope == HTTPScopeName && strings.Contains(span.name, "/api/health/readiness") {
			t.Errorf("readiness traced: %v", span)
		}
		if span.attributes["db.query.text"] == "select 2" {
			t.Errorf("readiness query traced: %v", span)
		}
	}
	if login == nil {
		t.Fatalf("no GET /login server span among %d spans", len(spans))
	}
	if login.kind != serverSpanKind || !traceIDPattern.MatchString(login.traceID) {
		t.Errorf("login span %+v", *login)
	}
	if login.attributes["http.route"] != "/login" || login.attributes["http.request.method"] != "GET" {
		t.Errorf("login attributes %v", login.attributes)
	}
	if login.resource["service.version"] != "test" || login.resource["k8s.namespace.name"] != "e2e" {
		t.Errorf("resource %v", login.resource)
	}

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
	if !found {
		t.Error("no postgres span whose parent is a SERVER span in the same trace")
	}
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
	if log == nil {
		t.Fatalf("no failed login log among %d records", len(logs))
	}
	if log.severity != "WARN" || log.serviceName != testServiceName || !traceIDPattern.MatchString(log.traceID) {
		t.Errorf("log %+v", *log)
	}
	if log.scope != "auth.providers" || log.attributes["user_id"] != userID {
		t.Errorf("scope %q attributes %v", log.scope, log.attributes)
	}
	for _, span := range capturedSpans(t, endpoint, runID) {
		if span.traceID == log.traceID && span.kind == serverSpanKind {
			return
		}
	}
	t.Error("no SERVER span in the trace of the log")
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
		if !hasPoint(metrics, e.name, e.attrs) {
			t.Errorf("missing %s %v", e.name, e.attrs)
		}
	}
	for _, table := range TrackedTables {
		if !hasPoint(metrics, "ekartoteka.db.size", attrs{"table": table}) {
			t.Errorf("db.size has no %s", table)
		}
	}
	for _, status := range []string{"draft", "active", "closed", "archived"} {
		found := false
		for _, p := range metrics["ekartoteka.voting.count"] {
			found = found || p.attributes["status"] == status
		}
		if !found {
			t.Errorf("voting.count has no %s", status)
		}
	}
	if len(metrics["http.server.request.duration"]) == 0 {
		t.Error("no http.server.request.duration")
	}
	if !hasRuntimeMetric(metrics) {
		t.Error("no Go runtime metric")
	}
	for _, name := range []string{
		"go.memory.used", "go.goroutine.count", "go.memory.gc.goal", "go.schedule.duration",
		"go.memory.gc.cycles", "go.memory.gc.pause.duration",
	} {
		if len(metrics[name]) == 0 {
			t.Errorf("runtime metric %s missing (dashboard)", name)
		}
	}
	routed := false
	for _, p := range metrics["http.server.request.duration"] {
		routed = routed || p.attributes["http.route"] == "/login"
	}
	if !routed {
		t.Error("http.server.request.duration has no http.route=/login (dashboard groups by it)")
	}
}

func hasRuntimeMetric(metrics map[string][]point) bool {
	for name := range metrics {
		if strings.HasPrefix(name, "go.") {
			return true
		}
	}
	return false
}
