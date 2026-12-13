package telemetry

import (
	"errors"
	"time"

	collogspb "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/protobuf/proto"
)

const browserScope = "ekartoteka-web"

var errTooManyRecords = errors.New("too many records")

// cleanBrowserTraces decodes a browser span export and rebuilds it from
// validated fields only, under the server's resource and scope. One invalid
// span rejects the whole export.
func cleanBrowserTraces(body []byte, res *resourcepb.Resource, now time.Time) (proto.Message, int, error) {
	var request coltracepb.ExportTraceServiceRequest
	if err := proto.Unmarshal(body, &request); err != nil {
		return nil, 0, err
	}
	var spans []*tracepb.Span
	for _, resourceSpans := range request.GetResourceSpans() {
		for _, scopeSpans := range resourceSpans.GetScopeSpans() {
			for _, span := range scopeSpans.GetSpans() {
				if len(spans) == browserMaxRecords {
					return nil, 0, errTooManyRecords
				}
				clean, err := validSpan(span, now)
				if err != nil {
					return nil, 0, err
				}
				spans = append(spans, clean)
			}
		}
	}
	return &coltracepb.ExportTraceServiceRequest{ResourceSpans: []*tracepb.ResourceSpans{{
		Resource:   res,
		ScopeSpans: []*tracepb.ScopeSpans{{Scope: &commonpb.InstrumentationScope{Name: browserScope}, Spans: spans}},
	}}}, len(spans), nil
}

// cleanBrowserLogs does the same for web vitals, the only records accepted.
func cleanBrowserLogs(body []byte, res *resourcepb.Resource, now time.Time) (proto.Message, int, error) {
	var request collogspb.ExportLogsServiceRequest
	if err := proto.Unmarshal(body, &request); err != nil {
		return nil, 0, err
	}
	var records []*logspb.LogRecord
	for _, resourceLogs := range request.GetResourceLogs() {
		for _, scopeLogs := range resourceLogs.GetScopeLogs() {
			for _, record := range scopeLogs.GetLogRecords() {
				if len(records) == browserMaxRecords {
					return nil, 0, errTooManyRecords
				}
				clean, err := validWebVital(record, now)
				if err != nil {
					return nil, 0, err
				}
				records = append(records, clean)
			}
		}
	}
	return &collogspb.ExportLogsServiceRequest{ResourceLogs: []*logspb.ResourceLogs{{
		Resource:  res,
		ScopeLogs: []*logspb.ScopeLogs{{Scope: &commonpb.InstrumentationScope{Name: browserScope}, LogRecords: records}},
	}}}, len(records), nil
}
