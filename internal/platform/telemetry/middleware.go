package telemetry

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

// HTTPScopeName is the instrumentation scope of the server spans and the
// http.server.request.duration metric.
const HTTPScopeName = otelhttp.ScopeName

// HTTPMiddleware makes one SERVER span per request, named `METHOD /route`
// after the matched route pattern (the normalised path when no route
// matched), with the HTTP semantic-convention attributes and W3C
// trace-context propagation. Health probes and static files are not traced,
// and neither are the SQL statements they run.
//
// Install it as the router's outermost middleware. Gin has already matched
// the route when it runs, so c.FullPath gives the pattern even when no
// resolver is configured; a resolver (httpx.Router.Pattern) takes precedence
// and also names the page shell's routes.
func HTTPMiddleware(opts ...Option) gin.HandlerFunc {
	var settings middlewareSettings
	for _, opt := range opts {
		opt(&settings)
	}
	instrument := otelhttp.NewMiddleware("",
		otelhttp.WithSpanNameFormatter(spanName),
		otelhttp.WithRouteTracking(),
	)
	return func(c *gin.Context) {
		r := c.Request
		if !tracedRequest(r) {
			c.Request = r.WithContext(untraced.Mark(r.Context()))
			c.Next()
			return
		}
		pattern := ginPattern(c)
		if pattern == "" && settings.routePattern != nil {
			pattern = settings.routePattern(r)
		}
		if pattern != "" {
			r = r.WithContext(r.Context())
			r.Pattern = pattern
		}
		c.Request = r
		next := http.HandlerFunc(func(traced http.ResponseWriter, req *http.Request) {
			c.Request = req
			writer := &statusWriter{ResponseWriter: c.Writer, traced: traced}
			c.Writer = writer
			c.Next()
			writer.commit()
			c.Writer = writer.ResponseWriter
		})
		instrument(withRouteAttribute(next)).ServeHTTP(c.Writer, r)
	}
}

// ginPattern is the route template Gin matched ("GET /api/admin/hoa/:hoaId"),
// the form spanName uses.
func ginPattern(c *gin.Context) string {
	fullPath := c.FullPath()
	if fullPath == "" {
		return ""
	}
	method := c.Request.Method
	if method == http.MethodHead {
		method = http.MethodGet // a GET route serves HEAD under its own pattern
	}
	return method + " " + fullPath
}

// Option configures HTTPMiddleware.
type Option func(*middlewareSettings)

type middlewareSettings struct {
	routePattern func(*http.Request) string
}

// WithRoutePattern names spans after routes Gin itself cannot see (the page
// shell) when Gin matched none.
func WithRoutePattern(resolve func(*http.Request) string) Option {
	return func(s *middlewareSettings) { s.routePattern = resolve }
}

// withRouteAttribute adds http.route to the server span once the matched
// pattern is known on the request.
func withRouteAttribute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		if route := routeOf(r.Pattern); route != "" {
			trace.SpanFromContext(r.Context()).SetAttributes(semconv.HTTPRoute(route))
		}
	})
}
