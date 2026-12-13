package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// ActiveTraceID returns the trace ID of the span in ctx, or "" when there is
// no valid span (tracing disabled or an untraced request).
func ActiveTraceID(ctx context.Context) string {
	spanContext := trace.SpanContextFromContext(ctx)
	if !spanContext.IsValid() {
		return ""
	}
	return spanContext.TraceID().String()
}
