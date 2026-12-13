package httpx

import (
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// AccessLog writes one line per completed request on the http logger:
// method, route pattern, status, duration and bytes, with the request,
// trace and user fields from the context. 2xx/3xx log at info, 4xx at
// warn, 5xx at error; health probes and static assets log at debug.
// Query strings, bodies and client addresses are never logged. The
// optional fallback names routes Gin did not match (the page shell).
func AccessLog(logger *zap.Logger, fallbacks ...func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()

		route := c.FullPath()
		if route == "" {
			for _, fallback := range fallbacks {
				if route = fallback(c); route != "" {
					break
				}
			}
		}
		// Fallbacks name "METHOD /path"; the field is the pattern only
		// (method is its own field).
		if _, rest, found := strings.Cut(route, " "); found && strings.HasPrefix(rest, "/") {
			route = rest
		}
		status := c.Writer.Status()
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("route", route),
			zap.Int("status", status),
			zap.Float64("duration_ms", float64(time.Since(started))/float64(time.Millisecond)),
			zap.Int("bytes", c.Writer.Size()),
		}
		log := logging.FromContext(c.Request.Context(), logger)
		switch {
		case isDebugPath(c.Request.URL.Path):
			log.Debug("request", fields...)
		case status >= 500:
			log.Error("request", fields...)
		case status >= 400:
			log.Warn("request", fields...)
		default:
			log.Info("request", fields...)
		}
	}
}

func isDebugPath(pathname string) bool {
	if strings.HasPrefix(pathname, "/api/health") {
		return true
	}
	switch path.Ext(pathname) {
	case ".js", ".css", ".map", ".png", ".jpg", ".jpeg", ".gif", ".svg", ".ico", ".woff", ".woff2", ".ttf", ".txt", ".webmanifest":
		return true
	default:
		return false
	}
}
