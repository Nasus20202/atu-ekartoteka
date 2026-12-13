package telemetry

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel/propagation"
)

// OutgoingClient is an HTTP client for third-party APIs (Turnstile, Google):
// each request becomes a CLIENT span, `METHOD host`, under the span of the
// request that made it. No trace context is sent to the third party, and the
// sanitizing exporter strips the query from the recorded URL.
func OutgoingClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: otelhttp.NewTransport(http.DefaultTransport,
			otelhttp.WithPropagators(propagation.NewCompositeTextMapPropagator()),
			otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
				return r.Method + " " + r.URL.Host
			}),
		),
	}
}
