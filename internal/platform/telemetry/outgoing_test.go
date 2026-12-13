package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

func TestOutgoingClientTracesCallsWithoutSendingTheTrace(t *testing.T) {
	exporter := useTracing(t)
	var traceHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceHeader = r.Header.Get("Traceparent")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	ctx, parent := otel.Tracer("test").Start(context.Background(), "POST /api/auth/login")

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+"/siteverify?secret=x", strings.NewReader("token"))
	require.NoError(t, err)
	response, err := OutgoingClient(time.Second).Do(request)
	require.NoError(t, err)
	require.NoError(t, response.Body.Close())
	parent.End()

	assert.Empty(t, traceHeader, "trace context sent to a third party")
	spans := exporter.GetSpans()
	require.Len(t, spans, 2, "spans %v", spans)
	call := spans[0]
	assert.Equal(t, "POST "+strings.TrimPrefix(server.URL, "http://"), call.Name)
	assert.Equal(t, trace.SpanKindClient, call.SpanKind)
	assert.Equal(t, parent.SpanContext().SpanID(), call.Parent.SpanID(), "the call is a child of the request")
	assert.NotContains(t, dump(call.Attributes), "secret=x", "query recorded")
}
