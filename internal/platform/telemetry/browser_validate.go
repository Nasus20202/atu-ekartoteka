package telemetry

import (
	"errors"
	"math"
	"net/url"
	"regexp"
	"strings"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
)

const (
	traceIDBytes      = 16
	spanIDBytes       = 8
	webVitalEvent     = "browser.web_vital"
	pageSpanName      = "page"
	pageRouteKey      = "page.route"
	browserClockSkew  = time.Hour
	browserMaxSpan    = time.Hour
	maxVitalValue     = 600_000 // ms; CLS is a small fraction
	httpStatusMinimum = 100
	httpStatusMaximum = 599
)

var (
	errInvalidRecord = errors.New("invalid browser record")

	// "page /dashboard/charges/$year" (the SPA route) or "page" before the
	// route resolved; fetch spans are named after the method.
	pageRoutePattern  = regexp.MustCompile(`^/[A-Za-z0-9_$./-]{0,127}$`)
	fetchNamePattern  = regexp.MustCompile(`^(HTTP )?(GET|POST|PUT|PATCH|DELETE)$`)
	httpMethods       = map[string]bool{"GET": true, "POST": true, "PUT": true, "PATCH": true, "DELETE": true}
	vitalIDPattern    = regexp.MustCompile(`^v\d{1,3}-[0-9-]{1,40}$`)
	vitalNames        = map[string]bool{"cls": true, "fcp": true, "inp": true, "lcp": true, "ttfb": true}
	vitalRatings      = map[string]bool{"good": true, "needs-improvement": true, "poor": true}
	vitalNavigations  = map[string]bool{"navigate": true, "reload": true, "back-forward": true, "back-forward-cache": true, "prerender": true, "restore": true, "soft-navigation": true}
	methodKeys        = []string{"http.request.method", "http.method"}
	statusKeys        = []string{"http.response.status_code", "http.status_code"}
	urlKeys           = []string{"url.full", "http.url"}
	allowedSpanKinds  = map[tracepb.Span_SpanKind]bool{tracepb.Span_SPAN_KIND_INTERNAL: true, tracepb.Span_SPAN_KIND_CLIENT: true}
	allowedSpanStatus = map[tracepb.Status_StatusCode]bool{tracepb.Status_STATUS_CODE_UNSET: true, tracepb.Status_STATUS_CODE_OK: true, tracepb.Status_STATUS_CODE_ERROR: true}
)

// validSpan rebuilds a page span or a fetch span of an /api/ call from the
// fields that pass the checks; anything else is an error.
func validSpan(span *tracepb.Span, now time.Time) (*tracepb.Span, error) {
	parent := span.GetParentSpanId()
	if len(span.GetTraceId()) != traceIDBytes || len(span.GetSpanId()) != spanIDBytes ||
		(len(parent) != 0 && len(parent) != spanIDBytes) ||
		!allowedSpanKinds[span.GetKind()] || !allowedSpanStatus[span.GetStatus().GetCode()] ||
		!validInterval(span.GetStartTimeUnixNano(), span.GetEndTimeUnixNano(), now) {
		return nil, errInvalidRecord
	}
	attributes := attributeIndex(span.GetAttributes())
	clean := &tracepb.Span{
		TraceId: span.GetTraceId(), SpanId: span.GetSpanId(), ParentSpanId: parent,
		Kind: span.GetKind(), Name: span.GetName(),
		StartTimeUnixNano: span.GetStartTimeUnixNano(), EndTimeUnixNano: span.GetEndTimeUnixNano(),
		Status: &tracepb.Status{Code: span.GetStatus().GetCode()},
	}
	if name, isPage := strings.CutPrefix(span.GetName(), pageSpanName); isPage {
		route := strings.TrimPrefix(name, " ")
		if name != "" && (!strings.HasPrefix(name, " ") || !pageRoutePattern.MatchString(route)) {
			return nil, errInvalidRecord
		}
		if route != "" {
			clean.Attributes = []*commonpb.KeyValue{stringValue(pageRouteKey, route)}
		}
		return clean, nil
	}
	method := firstString(attributes, methodKeys)
	path := apiPath(firstString(attributes, urlKeys))
	status, hasStatus := firstInt(attributes, statusKeys)
	if !fetchNamePattern.MatchString(span.GetName()) || !httpMethods[method] || path == "" ||
		(hasStatus && (status < httpStatusMinimum || status > httpStatusMaximum)) {
		return nil, errInvalidRecord
	}
	clean.Name = method + " " + normalizeSpanPath(path)
	clean.Attributes = []*commonpb.KeyValue{stringValue("http.request.method", method), stringValue("url.path", path)}
	// A request that failed in the network has no status.
	if hasStatus {
		clean.Attributes = append(clean.Attributes, &commonpb.KeyValue{
			Key: "http.response.status_code", Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_IntValue{IntValue: status}},
		})
	}
	return clean, nil
}

// validWebVital rebuilds a web vital record from checked attributes.
func validWebVital(record *logspb.LogRecord, now time.Time) (*logspb.LogRecord, error) {
	attributes := attributeIndex(record.GetAttributes())
	name := attributes["browser.web_vital.name"].GetStringValue()
	rating := attributes["browser.web_vital.rating"].GetStringValue()
	value := number(attributes["browser.web_vital.value"])
	delta := number(attributes["browser.web_vital.delta"])
	id := attributes["browser.web_vital.id"].GetStringValue()
	navigation := attributes["browser.web_vital.navigation_type"].GetStringValue()
	at := record.GetTimeUnixNano()
	if at == 0 {
		at = record.GetObservedTimeUnixNano()
	}
	if record.GetEventName() != webVitalEvent || !vitalNames[name] || !vitalRatings[rating] ||
		!validNumber(value) || !validNumber(math.Abs(delta)) || !vitalIDPattern.MatchString(id) ||
		(navigation != "" && !vitalNavigations[navigation]) || !validInterval(at, at, now) {
		return nil, errInvalidRecord
	}
	clean := []*commonpb.KeyValue{
		stringValue("browser.web_vital.name", name), stringValue("browser.web_vital.rating", rating),
		doubleValue("browser.web_vital.value", value), doubleValue("browser.web_vital.delta", delta),
		stringValue("browser.web_vital.id", id),
	}
	if navigation != "" {
		clean = append(clean, stringValue("browser.web_vital.navigation_type", navigation))
	}
	return &logspb.LogRecord{
		EventName: webVitalEvent, TimeUnixNano: at, ObservedTimeUnixNano: uint64(now.UnixNano()),
		SeverityNumber: logspb.SeverityNumber_SEVERITY_NUMBER_INFO, SeverityText: "INFO", Attributes: clean,
	}, nil
}

// validInterval: a start no further than the clock skew from now, and an end
// after it within browserMaxSpan.
func validInterval(start, end uint64, now time.Time) bool {
	if start == 0 || end < start {
		return false
	}
	at := time.Unix(0, int64(start)) //nolint:gosec // G115: compared against now below
	return at.After(now.Add(-browserClockSkew)) && at.Before(now.Add(browserClockSkew)) &&
		time.Duration(end-start) <= browserMaxSpan //nolint:gosec // G115: end >= start
}

// number reads a numeric attribute: the exporter sends a whole number as an
// integer and any other as a double. Anything else is NaN, so it is refused.
func number(value *commonpb.AnyValue) float64 {
	switch v := value.GetValue().(type) {
	case *commonpb.AnyValue_DoubleValue:
		return v.DoubleValue
	case *commonpb.AnyValue_IntValue:
		return float64(v.IntValue)
	}
	return math.NaN()
}

func validNumber(value float64) bool {
	return !math.IsNaN(value) && value >= 0 && value <= maxVitalValue
}

// apiPath is the path of a same-app /api/ URL, or "" for anything else.
func apiPath(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil || !strings.HasPrefix(parsed.Path, apiPrefix) || len(parsed.Path) > browserTextLimit {
		return ""
	}
	return parsed.Path
}

func attributeIndex(attributes []*commonpb.KeyValue) map[string]*commonpb.AnyValue {
	index := make(map[string]*commonpb.AnyValue, len(attributes))
	for _, kv := range attributes {
		index[kv.GetKey()] = kv.GetValue()
	}
	return index
}

func firstString(index map[string]*commonpb.AnyValue, keys []string) string {
	for _, key := range keys {
		if value := index[key].GetStringValue(); value != "" {
			return value
		}
	}
	return ""
}

func firstInt(index map[string]*commonpb.AnyValue, keys []string) (int64, bool) {
	for _, key := range keys {
		if value, ok := index[key].GetValue().(*commonpb.AnyValue_IntValue); ok {
			return value.IntValue, true
		}
	}
	return 0, false
}

func stringValue(key, value string) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_StringValue{StringValue: value}}}
}

func doubleValue(key string, value float64) *commonpb.KeyValue {
	return &commonpb.KeyValue{Key: key, Value: &commonpb.AnyValue{Value: &commonpb.AnyValue_DoubleValue{DoubleValue: value}}}
}
