package telemetry

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	collogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

type fakeCollector struct {
	mu     sync.Mutex
	bodies map[string][]byte
}

func startCollector(t *testing.T) (*fakeCollector, string) {
	t.Helper()
	collector := &fakeCollector{bodies: map[string][]byte{}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		collector.mu.Lock()
		collector.bodies[r.URL.Path] = body
		collector.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(server.Close)
	return collector, server.URL
}

func (f *fakeCollector) body(path string) []byte {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies[path]
}

func browserEngine(t *testing.T, endpoint string) *gin.Engine {
	t.Helper()
	return browserEngineOver(t, Settings{ExporterEndpoint: endpoint})
}

func browserEngineOver(t *testing.T, settings Settings) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	browser, err := NewBrowser(context.Background(), Config{Settings: settings})
	require.NoError(t, err)
	t.Cleanup(func() { _ = browser.Close() })
	engine := gin.New()
	engine.POST(BrowserTracesPath, browser.Traces)
	engine.POST(BrowserLogsPath, browser.Logs)
	return engine
}

func post(engine http.Handler, path string, body []byte) int {
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body)))
	return recorder.Code
}

func str(key, value string) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: value}}}
}

func marshal(t *testing.T, message proto.Message) []byte {
	t.Helper()
	body, err := proto.Marshal(message)
	require.NoError(t, err)
	return body
}

func TestBrowserTracesForwardOnlyAllowedData(t *testing.T) {
	collector, endpoint := startCollector(t)
	engine := browserEngine(t, endpoint)
	request := &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
		Resource:   &resourcepb.Resource{Attributes: []*commonpb.KeyValue{str("service.name", "spoofed")}},
		ScopeSpans: []*tracepb.ScopeSpans{{Spans: []*tracepb.Span{pageSpan(), fetchSpan()}}},
	}}}

	require.Equal(t, http.StatusNoContent, post(engine, BrowserTracesPath, marshal(t, request)))

	var forwarded coltracepb.ExportTraceServiceRequest
	require.NoError(t, proto.Unmarshal(collector.body("/v1/traces"), &forwarded))
	dumped := forwarded.String()
	for _, secret := range []string{"secret", "canary", "spoofed", "app.example"} {
		assert.NotContains(t, dumped, secret, "forwarded %s", dumped)
	}
	assert.Contains(t, dumped, "atu-ekartoteka-web", "the server sets the service")
	spans := forwarded.GetResourceSpans()[0].GetScopeSpans()[0].GetSpans()
	require.Len(t, spans, 2, "spans %v", spans)
	assert.Equal(t, "/dashboard/charges/$year", spans[0].GetAttributes()[0].GetValue().GetStringValue())
	attributes := map[string]string{}
	for _, kv := range spans[1].GetAttributes() {
		attributes[kv.GetKey()] = kv.GetValue().String()
	}
	assert.Len(t, attributes, 3, "only method, path and status: %v", attributes)
	assert.Contains(t, attributes["url.path"], "/api/charges/2026", "attributes %v", attributes)
	assert.Equal(t, "GET /api/charges/*", spans[1].GetName(), "named like a server span")
	assert.Empty(t, spans[1].GetEvents(), "events are dropped")

	failed := fetchSpan()
	failed.Attributes = failed.Attributes[:2]
	network := &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
		ScopeSpans: []*tracepb.ScopeSpans{{Spans: []*tracepb.Span{failed}}},
	}}}
	assert.Equal(t, http.StatusNoContent, post(engine, BrowserTracesPath, marshal(t, network)), "a network error has no status")
}

// Every rule rejects the whole export, so nothing of it is forwarded.
func TestBrowserTracesRejectAnInvalidSpan(t *testing.T) {
	collector, endpoint := startCollector(t)
	engine := browserEngine(t, endpoint)
	breakers := map[string]func(*tracepb.Span){
		"short trace id": func(s *tracepb.Span) { s.TraceId = []byte{1} },
		"server kind":    func(s *tracepb.Span) { s.Kind = tracepb.Span_SPAN_KIND_SERVER },
		"old":            func(s *tracepb.Span) { s.StartTimeUnixNano -= uint64(2 * time.Hour) },
		"ends before":    func(s *tracepb.Span) { s.EndTimeUnixNano = s.StartTimeUnixNano - 1 },
		"other name":     func(s *tracepb.Span) { s.Name = "anything" },
		"page route":     func(s *tracepb.Span) { s.Name = "page <script>" },
		"not the api":    func(s *tracepb.Span) { s.Attributes[0] = str("url.full", "https://evil.example/x") },
		"unknown method": func(s *tracepb.Span) { s.Attributes[1] = str("http.method", "TRACE") },
		"status range":   func(s *tracepb.Span) { s.Attributes[2].Value.Value = &commonpb.AnyValue_IntValue{IntValue: 42} },
	}
	for name, breakSpan := range breakers {
		span := fetchSpan()
		if name == "page route" {
			span = pageSpan()
		}
		breakSpan(span)
		request := &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
			ScopeSpans: []*tracepb.ScopeSpans{{Spans: []*tracepb.Span{pageSpan(), span}}},
		}}}
		assert.Equal(t, http.StatusBadRequest, post(engine, BrowserTracesPath, marshal(t, request)), name)
	}
	assert.Empty(t, collector.body("/v1/traces"), "nothing forwarded")
}

func pageSpan() *tracepb.Span {
	start := uint64(time.Now().UnixNano())
	return &tracepb.Span{
		TraceId: bytes.Repeat([]byte{1}, 16), SpanId: bytes.Repeat([]byte{3}, 8), Name: "page /dashboard/charges/$year",
		Kind: tracepb.Span_SPAN_KIND_INTERNAL, StartTimeUnixNano: start, EndTimeUnixNano: start + uint64(time.Second),
	}
}

func fetchSpan() *tracepb.Span {
	span := pageSpan()
	span.SpanId, span.ParentSpanId = bytes.Repeat([]byte{2}, 8), bytes.Repeat([]byte{3}, 8)
	span.Name, span.Kind = "HTTP GET", tracepb.Span_SPAN_KIND_CLIENT
	span.Attributes = []*commonpb.KeyValue{
		str("url.full", "https://app.example/api/charges/2026?token=secret#x"),
		str("http.method", "GET"),
		{Key: "http.status_code", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: 200}}},
		str("user.email", "canary@example.com"),
	}
	span.Events = []*tracepb.Span_Event{{Name: "secret event"}}
	return span
}

func TestBrowserLogsForwardOnlyWebVitals(t *testing.T) {
	collector, endpoint := startCollector(t)
	engine := browserEngine(t, endpoint)
	request := &collogspb.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{
		ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{webVital()}}},
	}}}

	require.Equal(t, http.StatusNoContent, post(engine, BrowserLogsPath, marshal(t, request)))
	bad := map[string]func(*logspb.LogRecord){
		"other event":  func(r *logspb.LogRecord) { r.EventName = "console.log" },
		"other vital":  func(r *logspb.LogRecord) { r.Attributes[0] = str("browser.web_vital.name", "canary") },
		"bad rating":   func(r *logspb.LogRecord) { r.Attributes[1] = str("browser.web_vital.rating", "great") },
		"negative":     func(r *logspb.LogRecord) { r.Attributes[2] = dbl("browser.web_vital.value", -1) },
		"text value":   func(r *logspb.LogRecord) { r.Attributes[2] = str("browser.web_vital.value", "812") },
		"bad id":       func(r *logspb.LogRecord) { r.Attributes[4] = str("browser.web_vital.id", "<x>") },
		"no timestamp": func(r *logspb.LogRecord) { r.TimeUnixNano, r.ObservedTimeUnixNano = 0, 0 },
	}
	for name, breakRecord := range bad {
		record := webVital()
		breakRecord(record)
		invalid := &collogspb.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{
			ScopeLogs: []*logspb.ScopeLogs{{LogRecords: []*logspb.LogRecord{webVital(), record}}},
		}}}
		assert.Equal(t, http.StatusBadRequest, post(engine, BrowserLogsPath, marshal(t, invalid)), name)
	}

	var forwarded collogspb.ExportLogsServiceRequest
	require.NoError(t, proto.Unmarshal(collector.body("/v1/logs"), &forwarded))
	records := forwarded.GetResourceLogs()[0].GetScopeLogs()[0].GetLogRecords()
	require.Len(t, records, 1, "records %v", records)
	assert.NotContains(t, forwarded.String(), "canary", "forwarded %s", forwarded.String())
	assert.Equal(t, "lcp", records[0].GetAttributes()[0].GetValue().GetStringValue())
	assert.InDelta(t, 812.0, records[0].GetAttributes()[2].GetValue().GetDoubleValue(), 0, "an integer value is kept")
}

func webVital() *logspb.LogRecord {
	return &logspb.LogRecord{
		EventName: webVitalEvent, TimeUnixNano: uint64(time.Now().UnixNano()),
		Attributes: []*commonpb.KeyValue{
			str("browser.web_vital.name", "lcp"), str("browser.web_vital.rating", "good"),
			// The exporter sends a whole number as an integer.
			{Key: "browser.web_vital.value", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: 812}}},
			dbl("browser.web_vital.delta", 812.5),
			str("browser.web_vital.id", "v5-1765650000000-1234567890123"), str("note", "canary"),
		},
		Body: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: "canary body"}},
	}
}

func dbl(key string, value float64) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_DoubleValue{DoubleValue: value}}}
}

func TestBrowserRefusesBadInput(t *testing.T) {
	collector, endpoint := startCollector(t)
	engine := browserEngine(t, endpoint)

	assert.Equal(t, http.StatusBadRequest, post(engine, BrowserTracesPath, []byte("not protobuf \xff\xff")))
	assert.Equal(t, http.StatusRequestEntityTooLarge, post(engine, BrowserTracesPath, make([]byte, browserBodyLimit+1)))
	assert.Equal(t, http.StatusNoContent, post(engine, BrowserLogsPath, nil), "nothing to forward")
	many := &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{ScopeSpans: []*tracepb.ScopeSpans{{}}}}}
	for range browserMaxRecords + 1 {
		many.ResourceSpans[0].ScopeSpans[0].Spans = append(many.ResourceSpans[0].ScopeSpans[0].Spans, pageSpan())
	}
	assert.Equal(t, http.StatusBadRequest, post(engine, BrowserTracesPath, marshal(t, many)), "too many spans")
	assert.Empty(t, collector.body("/v1/logs"), "an empty export is not forwarded")

}

func TestDiscardBrowserAcceptsAndDrops(t *testing.T) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.POST(BrowserTracesPath, DiscardBrowser)
	assert.Equal(t, http.StatusNoContent, post(engine, BrowserTracesPath, []byte("x")))
}
