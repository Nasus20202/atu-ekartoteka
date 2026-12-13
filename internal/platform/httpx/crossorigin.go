package httpx

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// CrossOrigin refuses unsafe requests (anything but GET, HEAD and OPTIONS)
// that a browser marks as cross-origin, with 403 and the forbidden error.
// This is the only CSRF defence: there is no token. Requests without
// Sec-Fetch-Site and Origin (other servers, scripts) pass. The trusted
// origins are the public addresses of the app, so a proxy that rewrites the
// Host header does not turn the app's own pages into strangers.
func CrossOrigin(logger *zap.Logger, trusted ...string) (gin.HandlerFunc, error) {
	protection := http.NewCrossOriginProtection()
	for _, origin := range trusted {
		if err := protection.AddTrustedOrigin(origin); err != nil {
			return nil, fmt.Errorf("trusted origin %q: %w", origin, err)
		}
	}
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		logging.FromContext(r.Context(), logger).Warn("Cross-origin request refused", zap.Any("method", r.Method), zap.Any("path", r.URL.Path))
		WriteErrorCode(w, http.StatusForbidden, UnauthorizedMessage, CodeForbidden)
	}))
	handler := protection.Handler
	return func(c *gin.Context) {
		called := false
		next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			called = true
			c.Request = r
			c.Next()
		})
		handler(next).ServeHTTP(c.Writer, c.Request)
		if !called {
			c.Abort()
		}
	}, nil
}
