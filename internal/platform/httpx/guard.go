package httpx

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// guard enforces the policy of a route before its handler runs.
func (rt *Router) guard(policy Policy) gin.HandlerFunc {
	if policy.access == accessPublic {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		w := c.Writer
		r := c.Request
		identity, signedIn := Session(r.Context())

		if policy.access == accessUser {
			if !signedIn {
				deny(w, http.StatusUnauthorized, AuthRequiredMessage)
				c.Abort()
				return
			}
			c.Next()
			return
		}

		if !signedIn {
			if policy.attempt != "" {
				rt.logger.Warn(policy.attempt)
			}
			deny(w, http.StatusUnauthorized, UnauthorizedMessage)
			c.Abort()
			return
		}

		allowed, err := rt.admins.HasAdminAccess(r.Context(), identity.UserID)
		if err != nil {
			panic(err) // reported by the recovery middleware as a failed request
		}
		if !allowed {
			if policy.attempt != "" {
				rt.logger.Warn(policy.attempt, zap.Any("user_id", identity.UserID))
			}
			deny(w, http.StatusForbidden, UnauthorizedMessage)
			c.Abort()
			return
		}
		c.Next()
	}
}

func deny(w http.ResponseWriter, status int, message string) {
	WriteError(w, status, message)
}
