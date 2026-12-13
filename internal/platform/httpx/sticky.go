package httpx

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
)

// StickyCookieName is the read-your-writes cookie.
const StickyCookieName = "ekartoteka_writer_sticky"

const stickyDomain = "ekartoteka-sticky-writer-v1"

// StickyWriter returns the read-your-writes middleware: a valid sticky
// cookie marks the request context so database.Reader reads from the
// writer, and every successful mutating response (POST/PUT/PATCH/DELETE
// with a 2xx status) refreshes the cookie for window. The value is an
// expiry plus an HMAC signature over it, so any app instance sharing the
// secret accepts it. A zero window or empty key disables the middleware.
func StickyWriter(signingKey []byte, window time.Duration, secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(signingKey) == 0 || window <= 0 {
			c.Next()
			return
		}
		if cookie, err := c.Request.Cookie(StickyCookieName); err == nil && stickyValid(cookie.Value, signingKey, time.Now()) {
			c.Request = c.Request.WithContext(database.WithStickyWriter(c.Request.Context()))
		}
		c.Next()
		if isMutation(c.Request.Method) && c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
			http.SetCookie(c.Writer, &http.Cookie{ //nolint:gosec // Secure is the configured HTTPS flag, HttpOnly and SameSite are set below // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is the configured HTTPS flag
				Name:     StickyCookieName,
				Value:    stickyValue(signingKey, time.Now().Add(window)),
				Path:     "/",
				MaxAge:   int(window.Seconds()),
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteLaxMode,
			})
		}
	}
}

func isMutation(method string) bool {
	switch method {
	case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
		return true
	default:
		return false
	}
}

func stickyValue(key []byte, expires time.Time) string {
	payload := stickyDomain + "." + strconv.FormatInt(expires.Unix(), 10)
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(payload))
	return payload + "." + hex.EncodeToString(mac.Sum(nil))
}

func stickyValid(value string, key []byte, now time.Time) bool {
	parts := strings.Split(value, ".")
	if len(parts) != 3 || parts[0] != stickyDomain {
		return false
	}
	expires, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || now.Unix() >= expires {
		return false
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(stickyDomain + "." + parts[1]))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(parts[2]))
}
