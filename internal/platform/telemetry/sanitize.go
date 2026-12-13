package telemetry

import (
	"context"
	"slices"
	"strings"

	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Spans leave the process without URL query strings (single-use tokens travel
// there) and client or peer addresses. The older semantic-convention names are
// included so a different instrumentation cannot reintroduce them.
var (
	urlAttributes     = []attribute.Key{"url.full", "http.url", "http.target"}
	droppedAttributes = []attribute.Key{
		"url.query",
		"client.address",
		"network.peer.address",
		"http.client_ip",
		"net.peer.ip",
		"net.sock.peer.addr",
		"net.sock.host.addr",
	}
	droppedAttributePrefixes = []string{"http.request.header."}
)

func stripQuery(value string) string {
	path, _, _ := strings.Cut(value, "?")
	return path
}

// sanitizeSpanAttributes returns the attributes without the dropped keys and
// with the query string cut from the URL attributes, keeping their order.
func sanitizeSpanAttributes(attributes []attribute.KeyValue) []attribute.KeyValue {
	sanitized := make([]attribute.KeyValue, 0, len(attributes))
	for _, kv := range attributes {
		// otelgin sets an empty http.route when no route matched
		if dropped(kv.Key) || (kv.Key == semconv.HTTPRouteKey && kv.Value.AsString() == "") {
			continue
		}
		if slices.Contains(urlAttributes, kv.Key) && kv.Value.Type() == attribute.STRING {
			kv = attribute.String(string(kv.Key), stripQuery(kv.Value.AsString()))
		}
		sanitized = append(sanitized, kv)
	}
	return sanitized
}

func dropped(key attribute.Key) bool {
	if slices.Contains(droppedAttributes, key) {
		return true
	}
	for _, prefix := range droppedAttributePrefixes {
		if strings.HasPrefix(string(key), prefix) {
			return true
		}
	}
	return false
}

type sanitizedSpan struct {
	sdktrace.ReadOnlySpan
	attributes []attribute.KeyValue
}

func (s sanitizedSpan) Attributes() []attribute.KeyValue { return s.attributes }

type sanitizingExporter struct {
	next sdktrace.SpanExporter
}

// NewSanitizingExporter wraps a span exporter so every span is sanitized
// before it is handed on. Shutdown is delegated.
func NewSanitizingExporter(next sdktrace.SpanExporter) sdktrace.SpanExporter {
	return sanitizingExporter{next: next}
}

func (e sanitizingExporter) ExportSpans(ctx context.Context, spans []sdktrace.ReadOnlySpan) error {
	sanitized := make([]sdktrace.ReadOnlySpan, len(spans))
	for index, span := range spans {
		sanitized[index] = sanitizedSpan{ReadOnlySpan: span, attributes: sanitizeSpanAttributes(span.Attributes())}
	}
	return e.next.ExportSpans(ctx, sanitized)
}

func (e sanitizingExporter) Shutdown(ctx context.Context) error {
	return e.next.Shutdown(ctx)
}
