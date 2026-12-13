package telemetry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel/trace"
)

func TestActiveTraceID(t *testing.T) {
	t.Parallel()
	traceID, _ := trace.TraceIDFromHex("4bf92f3577b34da6a3ce929d0e0e4736")
	spanID, _ := trace.SpanIDFromHex("00f067aa0ba902b7")
	valid := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{
		TraceID: traceID, SpanID: spanID, TraceFlags: trace.FlagsSampled,
	}))
	invalid := trace.ContextWithSpanContext(context.Background(), trace.NewSpanContext(trace.SpanContextConfig{}))

	cases := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{"the trace ID of the active span", valid, "4bf92f3577b34da6a3ce929d0e0e4736"},
		{"empty when no span is active", context.Background(), ""},
		{"empty for an invalid span context", invalid, ""},
	}
	for _, tc := range cases {
		got := ActiveTraceID(tc.ctx)
		assert.Equal(t, tc.want, got, "%s: %q", tc.name, got)
	}
}
