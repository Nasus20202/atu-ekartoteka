package telemetry

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/stretchr/testify/require"
)

// The attributes a server span carries for GET /verify-email?token=abc123
// behind a proxy.
func serverSpanAttributes() []attribute.KeyValue {
	return []attribute.KeyValue{
		attribute.String("http.request.method", "GET"),
		attribute.Int("http.response.status_code", 200),
		attribute.String("http.route", "/verify-email"),
		attribute.String("url.full", "http://app.example/verify-email?token=abc123"),
		attribute.String("url.path", "/verify-email"),
		attribute.String("url.query", "?token=abc123"),
		attribute.String("url.scheme", "http"),
		attribute.String("server.address", "app.example"),
		attribute.String("client.address", "203.0.113.7"),
		attribute.String("network.peer.address", "10.0.0.5"),
		attribute.Int("network.peer.port", 51234),
		attribute.String("network.protocol.version", "1.1"),
		attribute.String("user_agent.original", "Mozilla/5.0"),
	}
}

func dump(attributes []attribute.KeyValue) string {
	return fmt.Sprint(attributes)
}

func TestSanitizeRemovesQueryAndAddresses(t *testing.T) {
	t.Parallel()
	got := sanitizeSpanAttributes(serverSpanAttributes())
	for _, secret := range []string{"abc123", "203.0.113.7", "10.0.0.5"} {
		assert.NotContains(t, dump(got), secret, "%s leaked: %v", secret, got)
	}
	value := attributeMap(attribute.NewSet(got...))["url.full"]
	assert.Equal(t, "http://app.example/verify-email", value, "url.full = %q", value)
}

func TestSanitizeOlderAttributesAndHeaders(t *testing.T) {
	t.Parallel()
	got := sanitizeSpanAttributes([]attribute.KeyValue{
		attribute.String("http.url", "http://app.example/a?token=x"),
		attribute.String("http.target", "/a?token=x"),
		attribute.String("http.client_ip", "203.0.113.7"),
		attribute.StringSlice("http.request.header.cookie", []string{"session=1"}),
	})
	want := map[string]string{"http.url": "http://app.example/a", "http.target": "/a"}
	assert.Equal(t, key(want), key(attributeMap(attribute.NewSet(got...))), "got %v", got)
}

func TestSanitizeKeepsAttributesWithoutPersonalData(t *testing.T) {
	t.Parallel()
	var keys []string
	for _, kv := range sanitizeSpanAttributes(serverSpanAttributes()) {
		keys = append(keys, string(kv.Key))
	}
	sort.Strings(keys)
	want := "http.request.method,http.response.status_code,http.route,network.peer.port,network.protocol.version,server.address,url.full,url.path,url.scheme,user_agent.original"
	assert.Equal(t, want, strings.Join(keys, ","), "kept %v", keys)
}

func exportThrough(t *testing.T, name string, attributes []attribute.KeyValue) tracetest.SpanStubs {
	t.Helper()
	inner := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(NewSanitizingExporter(inner)))
	_, span := provider.Tracer("test").Start(context.Background(), name)
	span.SetAttributes(attributes...)
	span.End()
	return inner.GetSpans()
}

func TestSanitizingExporterDoesNotTouchTheName(t *testing.T) {
	t.Parallel()
	spans := exportThrough(t, "GET /verify-email", serverSpanAttributes())
	require.Len(t, spans, 1, "spans %v", spans)
	require.Equal(t, "GET /verify-email", spans[0].Name, "spans %v", spans)
	assert.NotContains(t, dump(spans[0].Attributes), "abc123", "exported %v", spans[0].Attributes)
}

type shutdownRecorder struct {
	tracetest.InMemoryExporter
	shutdown bool
}

func (s *shutdownRecorder) Shutdown(context.Context) error {
	s.shutdown = true
	return nil
}

func TestSanitizingExporterDelegatesShutdown(t *testing.T) {
	t.Parallel()
	inner := &shutdownRecorder{}
	err := NewSanitizingExporter(inner).Shutdown(context.Background())
	require.NoError(t, err, "shutdown not delegated: %v", err)
	assert.True(t, inner.shutdown, "shutdown not delegated: %v", err)
}

func TestSanitizeDropsAnEmptyRoute(t *testing.T) {
	t.Parallel()
	got := sanitizeSpanAttributes([]attribute.KeyValue{attribute.String("http.route", ""), attribute.String("url.path", "/api/x")})
	assert.Equal(t, map[string]string{"url.path": "/api/x"}, attributeMap(attribute.NewSet(got...)), "got %v", got)
	kept := sanitizeSpanAttributes([]attribute.KeyValue{attribute.String("http.route", "/api/x")})
	assert.Len(t, kept, 1, "got %v", kept)
}
