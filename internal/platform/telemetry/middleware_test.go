package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// useTracing installs an in-memory tracer provider as the global one.
func useTracing(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(NewSanitizingExporter(exporter)))
	previous := otel.GetTracerProvider()
	previousPropagator := otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		otel.SetTextMapPropagator(previousPropagator)
	})
	return exporter
}

func testEngine(seen *trace.SpanContext, middleware ...gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	for _, mw := range middleware {
		engine.Use(mw)
	}
	ok := func(c *gin.Context) {
		if seen != nil {
			*seen = trace.SpanContextFromContext(c.Request.Context())
		}
		c.Writer.WriteHeader(http.StatusOK)
	}
	engine.GET("/login", ok)
	engine.GET("/api/account/me", ok)
	engine.POST("/api/auth/login", ok)
	engine.GET("/api/admin/hoa/:hoaId", ok)
	engine.GET("/api/health/readiness", ok)
	return engine
}

func serve(handler http.Handler, method, target string, header http.Header) {
	request := httptest.NewRequest(method, target, nil)
	for name, values := range header {
		request.Header[name] = values
	}
	handler.ServeHTTP(httptest.NewRecorder(), request)
}

func TestMiddlewareNamesServerSpansByRoute(t *testing.T) {
	exporter := useTracing(t)
	handler := testEngine(nil, HTTPMiddleware())

	serve(handler, http.MethodGet, "/api/account/me?x=1", nil)
	serve(handler, http.MethodPost, "/api/auth/login", nil)
	serve(handler, http.MethodGet, "/api/admin/hoa/cmiqi2top0006x0ko1234abcd", nil)
	serve(handler, http.MethodGet, "/api/charges/2025", nil)
	// Pages are the static shell: no span
	serve(handler, http.MethodGet, "/login", nil)

	var names []string
	for _, span := range exporter.GetSpans() {
		names = append(names, span.Name)
		assert.Equal(t, trace.SpanKindServer, span.SpanKind, "%s kind %v", span.Name, span.SpanKind)
		assert.Equal(t, HTTPScopeName, span.InstrumentationScope.Name, "%s scope %q", span.Name, span.InstrumentationScope.Name)
	}
	want := "GET /api/account/me,POST /api/auth/login,GET /api/admin/hoa/:hoaId,GET /api/charges/*"
	assert.Equal(t, want, strings.Join(names, ","), "names %v", names)
	route := attributeMapOf(exporter.GetSpans()[0].Attributes)["http.route"]
	assert.Equal(t, "/api/account/me", route, "http.route %q", route)
}

func TestMiddlewareSkipsHealthProbesAndTheirQueries(t *testing.T) {
	exporter := useTracing(t)
	var seen trace.SpanContext
	handler := testEngine(&seen, HTTPMiddleware())

	serve(handler, http.MethodGet, "/api/health/readiness", nil)

	spans := exporter.GetSpans()
	assert.Empty(t, spans, "spans %v", spans)
	assert.False(t, seen.IsValid(), "the probe handler got a span")
}

// The old rule matched the whole URL, so a query naming the probe hid the request.
func TestMiddlewareTracesAQueryThatMentionsTheProbe(t *testing.T) {
	exporter := useTracing(t)
	handler := testEngine(nil, HTTPMiddleware())

	serve(handler, http.MethodGet, "/api/account/me?next=/api/health", nil)

	spans := exporter.GetSpans()
	assert.Len(t, spans, 1, "spans %v", spans)
	assert.Equal(t, "GET /api/account/me", spans[0].Name, "spans %v", spans)
}

func TestMiddlewareContinuesAnIncomingTrace(t *testing.T) {
	exporter := useTracing(t)
	var seen trace.SpanContext
	handler := testEngine(&seen, HTTPMiddleware())

	serve(handler, http.MethodGet, "/api/account/me", http.Header{
		"Traceparent": {"00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"},
	})

	spans := exporter.GetSpans()
	require.Len(t, spans, 1, "spans %v", spans)
	got := spans[0].SpanContext.TraceID().String()
	assert.Equal(t, "4bf92f3577b34da6a3ce929d0e0e4736", got, "trace %s", got)
	got = spans[0].Parent.SpanID().String()
	assert.Equal(t, "00f067aa0ba902b7", got, "parent %s", got)
	assert.Equal(t, spans[0].SpanContext.SpanID(), seen.SpanID(), "the handler context does not carry the server span")
}

func TestMiddlewareSpanCarriesNoQueryOrClientAddress(t *testing.T) {
	exporter := useTracing(t)
	handler := testEngine(nil, HTTPMiddleware())

	serve(handler, http.MethodGet, "/api/auth/verify?token=abc123", http.Header{"X-Forwarded-For": {"203.0.113.7"}})

	spans := exporter.GetSpans()
	require.Len(t, spans, 1, "spans %v", spans)
	dumped := dump(spans[0].Attributes)
	for _, secret := range []string{"abc123", "203.0.113.7", "192.0.2.1"} {
		assert.NotContains(t, dumped, secret, "%s in %s", secret, dumped)
	}
	assert.Equal(t, "GET /api/auth/verify", spans[0].Name, "name %s", spans[0].Name)
}

type copyKey struct{}

func TestMiddlewareNamesSpansBehindARequestCopy(t *testing.T) {
	exporter := useTracing(t)
	copying := func(c *gin.Context) {
		c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), copyKey{}, 1))
		c.Next()
	}
	handler := testEngine(nil, HTTPMiddleware(), copying)

	serve(handler, http.MethodGet, "/api/account/me", nil)

	spans := exporter.GetSpans()
	assert.Len(t, spans, 1, "spans %v", spans)
	assert.Equal(t, "GET /api/account/me", spans[0].Name, "spans %v", spans)
}

// The span and the request metric carry the status the handlers wrote:
// handlers and gin write to c.Writer, not to the writer otelhttp passes on.
func TestMiddlewareRecordsTheWrittenStatus(t *testing.T) {
	exporter := useTracing(t)
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(HTTPMiddleware())
	engine.GET("/api/missing", func(c *gin.Context) { c.Writer.WriteHeader(http.StatusNotFound) })
	engine.GET("/api/fails", func(c *gin.Context) { c.String(http.StatusInternalServerError, "x") })

	serve(engine, http.MethodGet, "/api/missing", nil)
	serve(engine, http.MethodGet, "/api/fails", nil)
	serve(engine, http.MethodGet, "/api/no-route", nil)

	var statuses []string
	for _, span := range exporter.GetSpans() {
		for _, kv := range span.Attributes {
			if kv.Key == "http.response.status_code" {
				statuses = append(statuses, kv.Value.String())
			}
		}
	}
	assert.Equal(t, []string{"404", "500", "404"}, statuses, "statuses %v", statuses)
}
