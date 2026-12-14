package telemetry

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
)

func TestShouldIgnoreRequest(t *testing.T) {
	ignored := []string{
		"/api/health", "/api/health/readiness", "/api/health/liveness", "/api/telemetry/traces", "/api/telemetry/logs",
		"", "/", "/login", "/dashboard/charges/2025", "/assets/index-abc.js", "/favicon.ico", "/api",
	}
	for _, path := range ignored {
		assert.True(t, shouldIgnoreRequest(path), "%q should be ignored", path)
	}
	// /api/healthcheck is another path; every other API path is traced.
	traced := []string{"/api/healthcheck", "/api/telemetrys", "/api/account/me", "/api/settlements/x/file.pdf"}
	for _, path := range traced {
		assert.False(t, shouldIgnoreRequest(path), "%q should be traced", path)
	}
}

func TestNormalizeSpanPath(t *testing.T) {
	cases := map[string]string{
		"/api/users/123e4567-e89b-12d3-a456-426614174000/apartments/cmiqi2top0006x0ko1234abcd/2025?page=2": "/api/users/*/apartments/*/*",
		"/dashboard/charges": "/dashboard/charges",
	}
	for in, want := range cases {
		got := normalizeSpanPath(in)
		assert.Equal(t, want, got, "normalizeSpanPath(%q) = %q, want %q", in, got, want)
	}
}

func TestBuildResourceAttributes(t *testing.T) {
	got := buildResourceAttributes("1.0.0", Settings{K8sNamespace: "prod", K8sPodName: "pod-1"})
	want := []keyValue{{"service.version", "1.0.0"}, {"k8s.namespace.name", "prod"}, {"k8s.pod.name", "pod-1"}}
	assert.Equal(t, want, got, "with Kubernetes: %v, want %v", got, want)
	got = buildResourceAttributes("1.0.0", Settings{})
	assert.Equal(t, []keyValue{{"service.version", "1.0.0"}}, got, "without Kubernetes: %v", got)
}

func TestMergeResourceAttributes(t *testing.T) {
	got := mergeResourceAttributes("env=prod", []keyValue{{"a", "1"}, {"b", "2"}})
	assert.Equal(t, "env=prod,a=1,b=2", got, "append: %q", got)
	got = mergeResourceAttributes("", []keyValue{{"a", "1"}})
	assert.Equal(t, "a=1", got, "no existing: %q", got)
}

func TestMergedValuesWithSeparatorsSurviveParsing(t *testing.T) {
	merged := mergeResourceAttributes("env=prod", []keyValue{
		{"service.version", "1.0.0"},
		{"k8s.pod.name", "pod,a=b c"},
	})
	got, err := parseResourceAttributes(merged)
	want := []keyValue{{"env", "prod"}, {"service.version", "1.0.0"}, {"k8s.pod.name", "pod,a=b c"}}
	require.NoError(t, err, "%q parsed to %v %v", merged, got, err)
	assert.Equal(t, want, got, "%q parsed to %v %v", merged, got, err)
}

func TestMetricExportOptions(t *testing.T) {
	interval, timeout := metricExportOptions("")
	assert.Equal(t, 60*time.Second, interval, "default: %v %v", interval, timeout)
	assert.Equal(t, 30*time.Second, timeout, "default: %v %v", interval, timeout)
	interval, timeout = metricExportOptions("2000")
	assert.Equal(t, 2*time.Second, interval, "2000: %v %v", interval, timeout)
	assert.Equal(t, 2*time.Second, timeout, "2000: %v %v", interval, timeout)
	for _, value := range []string{"", "abc", "0", "-5", "1.5"} {
		interval, _ := metricExportOptions(value)
		assert.Equal(t, 60*time.Second, interval, "%q: %v", value, interval)
	}
}

func TestServiceNameAndEndpoint(t *testing.T) {
	got := (Settings{}).serviceName()
	assert.Equal(t, "atu-ekartoteka", got, "default service name %q", got)
	got = (Settings{ServiceName: "other"}).serviceName()
	assert.Equal(t, "other", got, "override %q", got)
	assert.False(t, (Settings{}).Enabled(), "Enabled follows OTEL_EXPORTER_ENDPOINT")
	assert.True(t, (Settings{ExporterEndpoint: "http://c:4318"}).Enabled(), "Enabled follows OTEL_EXPORTER_ENDPOINT")
	got = signalURL("http://c:4318/otlp", "traces")
	assert.Equal(t, "http://c:4318/otlp/v1/traces", got, "signalURL %q", got)
}

func TestParseResourceAttributes(t *testing.T) {
	got, err := parseResourceAttributes(" env = prod ,, team=a%2Cb")
	require.NoError(t, err, "parse: %v %v", got, err)
	assert.Equal(t, []keyValue{{"env", "prod"}, {"team", "a,b"}}, got, "parse: %v %v", got, err)
	for _, bad := range []string{"novalue", "a=b=c", "=x", "a=%zz"} {
		_, err := parseResourceAttributes(bad)
		require.Error(t, err, "%q should be rejected", bad)
	}
}

func TestRuntimeOptInsKeepTheOperatorsChoice(t *testing.T) {
	t.Setenv(runtimeOptInVariable, "go.cpu.time")
	enableRuntimeOptIns()
	got := os.Getenv(runtimeOptInVariable)
	assert.Equal(t, "go.cpu.time", got, "overwritten: %q", got)
}

func TestRuntimeOptInsDefault(t *testing.T) {
	t.Setenv(runtimeOptInVariable, "")
	err := os.Unsetenv(runtimeOptInVariable)
	require.NoError(t, err)
	enableRuntimeOptIns()
	got := os.Getenv(runtimeOptInVariable)
	assert.Equal(t, runtimeOptInMetrics, got, "default: %q", got)
}

func TestUsesGRPC(t *testing.T) {
	cases := map[string]struct{ useGRPC, valid bool }{
		"":              {false, true},
		"http/protobuf": {false, true},
		"grpc":          {true, true},
		"http/json":     {false, false},
		"GRPC":          {false, false},
	}
	for protocol, want := range cases {
		useGRPC, valid := usesGRPC(protocol)
		assert.Equal(t, want.useGRPC, useGRPC, "usesGRPC(%q)", protocol)
		assert.Equal(t, want.valid, valid, "usesGRPC(%q) valid", protocol)
	}
	assert.Equal(t, "grpc", protocolName(true))
	assert.Equal(t, "http/protobuf", protocolName(false))
}
