package telemetry

import (
	"os"
	"reflect"
	"testing"
	"time"
)

func TestShouldIgnoreRequest(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/health/readiness", "/api/health/liveness"} {
		if !shouldIgnoreRequest(path) {
			t.Errorf("%s should be ignored", path)
		}
	}
	// /api/healthcheck is another path; /_next no longer exists.
	for _, path := range []string{"/dashboard", "", "/api/healthcheck", "/_next/static/chunk.js", "/login"} {
		if shouldIgnoreRequest(path) {
			t.Errorf("%q should be traced", path)
		}
	}
}

func TestNormalizeSpanPath(t *testing.T) {
	cases := map[string]string{
		"/api/users/123e4567-e89b-12d3-a456-426614174000/apartments/cmiqi2top0006x0ko1234abcd/2025?page=2": "/api/users/*/apartments/*/*",
		"/dashboard/charges": "/dashboard/charges",
	}
	for in, want := range cases {
		if got := normalizeSpanPath(in); got != want {
			t.Errorf("normalizeSpanPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBuildResourceAttributes(t *testing.T) {
	got := buildResourceAttributes("1.0.0", Settings{K8sNamespace: "prod", K8sPodName: "pod-1"})
	want := []keyValue{{"service.version", "1.0.0"}, {"k8s.namespace.name", "prod"}, {"k8s.pod.name", "pod-1"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("with Kubernetes: %v, want %v", got, want)
	}
	got = buildResourceAttributes("1.0.0", Settings{})
	if !reflect.DeepEqual(got, []keyValue{{"service.version", "1.0.0"}}) {
		t.Errorf("without Kubernetes: %v", got)
	}
}

func TestMergeResourceAttributes(t *testing.T) {
	if got := mergeResourceAttributes("env=prod", []keyValue{{"a", "1"}, {"b", "2"}}); got != "env=prod,a=1,b=2" {
		t.Errorf("append: %q", got)
	}
	if got := mergeResourceAttributes("", []keyValue{{"a", "1"}}); got != "a=1" {
		t.Errorf("no existing: %q", got)
	}
}

func TestMergedValuesWithSeparatorsSurviveParsing(t *testing.T) {
	merged := mergeResourceAttributes("env=prod", []keyValue{
		{"service.version", "1.0.0"},
		{"k8s.pod.name", "pod,a=b c"},
	})
	got, err := parseResourceAttributes(merged)
	want := []keyValue{{"env", "prod"}, {"service.version", "1.0.0"}, {"k8s.pod.name", "pod,a=b c"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("%q parsed to %v %v", merged, got, err)
	}
}

func TestMetricExportOptions(t *testing.T) {
	interval, timeout := metricExportOptions("")
	if interval != 60*time.Second || timeout != 30*time.Second {
		t.Errorf("default: %v %v", interval, timeout)
	}
	interval, timeout = metricExportOptions("2000")
	if interval != 2*time.Second || timeout != 2*time.Second {
		t.Errorf("2000: %v %v", interval, timeout)
	}
	for _, value := range []string{"", "abc", "0", "-5", "1.5"} {
		if interval, _ := metricExportOptions(value); interval != 60*time.Second {
			t.Errorf("%q: %v", value, interval)
		}
	}
}

func TestServiceNameAndEndpoint(t *testing.T) {
	if got := (Settings{}).serviceName(); got != "atu-ekartoteka" {
		t.Errorf("default service name %q", got)
	}
	if got := (Settings{ServiceName: "other"}).serviceName(); got != "other" {
		t.Errorf("override %q", got)
	}
	if (Settings{}).Enabled() || !(Settings{ExporterEndpoint: "http://c:4318"}).Enabled() {
		t.Error("Enabled follows OTEL_EXPORTER_ENDPOINT")
	}
	if got := signalURL("http://c:4318/otlp", "traces"); got != "http://c:4318/otlp/v1/traces" {
		t.Errorf("signalURL %q", got)
	}
}

func TestParseResourceAttributes(t *testing.T) {
	got, err := parseResourceAttributes(" env = prod ,, team=a%2Cb")
	if err != nil || !reflect.DeepEqual(got, []keyValue{{"env", "prod"}, {"team", "a,b"}}) {
		t.Errorf("parse: %v %v", got, err)
	}
	for _, bad := range []string{"novalue", "a=b=c", "=x", "a=%zz"} {
		if _, err := parseResourceAttributes(bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestRuntimeOptInsKeepTheOperatorsChoice(t *testing.T) {
	t.Setenv(runtimeOptInVariable, "go.cpu.time")
	enableRuntimeOptIns()
	if got := os.Getenv(runtimeOptInVariable); got != "go.cpu.time" {
		t.Errorf("overwritten: %q", got)
	}
}

func TestRuntimeOptInsDefault(t *testing.T) {
	t.Setenv(runtimeOptInVariable, "")
	if err := os.Unsetenv(runtimeOptInVariable); err != nil {
		t.Fatal(err)
	}
	enableRuntimeOptIns()
	if got := os.Getenv(runtimeOptInVariable); got != runtimeOptInMetrics {
		t.Errorf("default: %q", got)
	}
}
