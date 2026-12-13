package telemetry

import (
	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

// HTTPScopeName is the instrumentation scope of the server spans and the
// http.server.request.duration metric.
const HTTPScopeName = otelgin.ScopeName

// HTTPMiddleware makes one SERVER span per API request (otelgin), named
// `METHOD /route` after the route Gin matched (the normalised path when none
// matched), with the status the client got. Pages, static files and the
// health probes are not traced, and neither are the SQL statements they run.
// Install it as the router's outermost middleware.
func HTTPMiddleware() gin.HandlerFunc {
	instrument := otelgin.Middleware("", otelgin.WithSpanNameFormatter(spanName))
	return func(c *gin.Context) {
		if shouldIgnoreRequest(c.Request.URL.Path) {
			c.Request = c.Request.WithContext(untraced.Mark(c.Request.Context()))
			c.Next()
			return
		}
		instrument(c)
	}
}
