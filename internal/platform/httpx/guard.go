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
		r := c.Request
		identity, signedIn := Session(r.Context())

		if policy.access == accessUser {
			if !signedIn {
				deny(c, http.StatusUnauthorized, AuthRequiredMessage)
				return
			}
			c.Next()
			return
		}

		if !signedIn {
			if policy.attempt != "" {
				rt.logger.Warn(policy.attempt)
			}
			deny(c, http.StatusUnauthorized, UnauthorizedMessage)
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
			deny(c, http.StatusForbidden, UnauthorizedMessage)
			return
		}
		c.Next()
	}
}

func deny(c *gin.Context, status int, message string) {
	WriteError(c, status, message)
}
