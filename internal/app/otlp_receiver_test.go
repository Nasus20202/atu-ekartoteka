package app

import (
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	"google.golang.org/protobuf/proto"
)

type receivedSpan struct {
	scope, name, traceID, spanID, parentSpanID string
	kind                                       int32
	attributes                                 map[string]string
}

type receivedLog struct {
	body, severity, traceID string
	attributes              map[string]string
}

// otlpReceiver is an OTLP/HTTP protobuf collector that keeps what it gets.
type otlpReceiver struct {
	mu      sync.Mutex
	spans   []receivedSpan
	logs    []receivedLog
	metrics map[string]int
	server  *httptest.Server
}

func newOTLPReceiver(t *testing.T) *otlpReceiver {
	t.Helper()
	receiver := &otlpReceiver{metrics: map[string]int{}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/traces", receiver.handle(&coltrace.ExportTraceServiceRequest{}))
	mux.HandleFunc("POST /v1/logs", receiver.handle(&collogs.ExportLogsServiceRequest{}))
	mux.HandleFunc("POST /v1/metrics", receiver.handle(&colmetrics.ExportMetricsServiceRequest{}))
	receiver.server = httptest.NewServer(mux)
	t.Cleanup(receiver.server.Close)
	return receiver
}

func (o *otlpReceiver) handle(template proto.Message) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		message := proto.Clone(template)
		proto.Reset(message)
		if err != nil || proto.Unmarshal(body, message) != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		o.mu.Lock()
		defer o.mu.Unlock()
		switch request := message.(type) {
		case *coltrace.ExportTraceServiceRequest:
			o.addSpans(request)
		case *collogs.ExportLogsServiceRequest:
			o.addLogs(request)
		case *colmetrics.ExportMetricsServiceRequest:
			for _, resource := range request.GetResourceMetrics() {
				for _, scope := range resource.GetScopeMetrics() {
					for _, m := range scope.GetMetrics() {
						o.metrics[m.GetName()]++
					}
				}
			}
		}
		w.WriteHeader(http.StatusOK)
	}
}

func (o *otlpReceiver) addSpans(request *coltrace.ExportTraceServiceRequest) {
	for _, resource := range request.GetResourceSpans() {
		for _, scope := range resource.GetScopeSpans() {
			for _, span := range scope.GetSpans() {
				o.spans = append(o.spans, receivedSpan{
					scope: scope.GetScope().GetName(), name: span.GetName(),
					traceID: hex.EncodeToString(span.GetTraceId()), spanID: hex.EncodeToString(span.GetSpanId()),
					parentSpanID: hex.EncodeToString(span.GetParentSpanId()), kind: int32(span.GetKind()),
					attributes: keyValues(span.GetAttributes()),
				})
			}
		}
	}
}

func (o *otlpReceiver) addLogs(request *collogs.ExportLogsServiceRequest) {
	for _, resource := range request.GetResourceLogs() {
		for _, scope := range resource.GetScopeLogs() {
			for _, record := range scope.GetLogRecords() {
				o.logs = append(o.logs, receivedLog{
					body: record.GetBody().GetStringValue(), severity: record.GetSeverityText(),
					traceID: hex.EncodeToString(record.GetTraceId()), attributes: keyValues(record.GetAttributes()),
				})
			}
		}
	}
}

func keyValues(attributes []*commonpb.KeyValue) map[string]string {
	out := map[string]string{}
	for _, kv := range attributes {
		value := kv.GetValue()
		switch {
		case value.GetStringValue() != "":
			out[kv.GetKey()] = value.GetStringValue()
		default:
			out[kv.GetKey()] = value.String()
		}
	}
	return out
}

func (o *otlpReceiver) snapshot() ([]receivedSpan, []receivedLog, map[string]int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	metrics := map[string]int{}
	for name, count := range o.metrics {
		metrics[name] = count
	}
	return append([]receivedSpan{}, o.spans...), append([]receivedLog{}, o.logs...), metrics
}
