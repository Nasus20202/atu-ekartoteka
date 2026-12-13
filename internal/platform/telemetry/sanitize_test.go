package telemetry

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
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
	got := sanitizeSpanAttributes(serverSpanAttributes())
	for _, secret := range []string{"abc123", "203.0.113.7", "10.0.0.5"} {
		if strings.Contains(dump(got), secret) {
			t.Errorf("%s leaked: %v", secret, got)
		}
	}
	if value := attributeMap(attribute.NewSet(got...))["url.full"]; value != "http://app.example/verify-email" {
		t.Errorf("url.full = %q", value)
	}
}

func TestSanitizeOlderAttributesAndHeaders(t *testing.T) {
	got := sanitizeSpanAttributes([]attribute.KeyValue{
		attribute.String("http.url", "http://app.example/a?token=x"),
		attribute.String("http.target", "/a?token=x"),
		attribute.String("http.client_ip", "203.0.113.7"),
		attribute.StringSlice("http.request.header.cookie", []string{"session=1"}),
	})
	want := map[string]string{"http.url": "http://app.example/a", "http.target": "/a"}
	if key(attributeMap(attribute.NewSet(got...))) != key(want) {
		t.Errorf("got %v", got)
	}
}

func TestSanitizeKeepsAttributesWithoutPersonalData(t *testing.T) {
	var keys []string
	for _, kv := range sanitizeSpanAttributes(serverSpanAttributes()) {
		keys = append(keys, string(kv.Key))
	}
	sort.Strings(keys)
	want := "http.request.method,http.response.status_code,http.route,network.peer.port,network.protocol.version,server.address,url.full,url.path,url.scheme,user_agent.original"
	if strings.Join(keys, ",") != want {
		t.Errorf("kept %v", keys)
	}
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
	spans := exportThrough(t, "GET /verify-email", serverSpanAttributes())
	if len(spans) != 1 || spans[0].Name != "GET /verify-email" {
		t.Fatalf("spans %v", spans)
	}
	if strings.Contains(dump(spans[0].Attributes), "abc123") {
		t.Errorf("exported %v", spans[0].Attributes)
	}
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
	inner := &shutdownRecorder{}
	if err := NewSanitizingExporter(inner).Shutdown(context.Background()); err != nil || !inner.shutdown {
		t.Errorf("shutdown not delegated: %v", err)
	}
}
