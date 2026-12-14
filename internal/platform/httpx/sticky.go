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

const (
	stickyDomain = "ekartoteka-sticky-writer-v1"
	readOnlyKey  = "httpx.read-only"
)

// StickyWriter returns the read-your-writes middleware: a valid sticky
// cookie marks the request context so database.Reader reads from the writer,
// and a successful mutating request (POST/PUT/PATCH/DELETE answering 2xx)
// refreshes the cookie for window. A route registered with ReadOnly never
// refreshes it.
//
// The cookie goes out with the first response header, not after the handler
// returns: once a body write has flushed the headers, net/http drops a later
// Set-Cookie. The value is an expiry plus an HMAC signature over it, so any
// app instance sharing the secret accepts it. A zero window or empty key
// disables the middleware.
func StickyWriter(signingKey []byte, window time.Duration, secure bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		if len(signingKey) == 0 || window <= 0 {
			c.Next()
			return
		}
		if cookie, err := c.Request.Cookie(StickyCookieName); err == nil && stickyValid(cookie.Value, signingKey, time.Now()) {
			c.Request = c.Request.WithContext(database.WithStickyWriter(c.Request.Context()))
		}
		writer := &stickyResponse{ResponseWriter: c.Writer}
		writer.renew = func(status int) {
			if !isMutation(c.Request.Method) || isReadOnly(c) || status < http.StatusOK || status >= http.StatusMultipleChoices {
				return
			}
			http.SetCookie(writer.ResponseWriter, &http.Cookie{ //nolint:gosec // Secure is the configured HTTPS flag, HttpOnly and SameSite are set below // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is the configured HTTPS flag
				Name:     StickyCookieName,
				Value:    stickyValue(signingKey, time.Now().Add(window)),
				Path:     "/",
				MaxAge:   int(window.Seconds()),
				HttpOnly: true,
				Secure:   secure,
				SameSite: http.SameSiteLaxMode,
			})
		}
		c.Writer = writer
		c.Next()
		c.Writer = writer.ResponseWriter
		// A handler that answers without writing anything (no body, no status)
		// has not sent its headers yet: the cookie is still in time.
		writer.beforeWrite(writer.Status())
	}
}

// ReadOnly marks a route whose handler never changes the database, so a
// successful answer does not make the client read from the writer. Register it
// with the handler: r.Post(policy, path, httpx.ReadOnly, h.read).
func ReadOnly(c *gin.Context) {
	c.Set(readOnlyKey, true)
	c.Next()
}

func isReadOnly(c *gin.Context) bool {
	value, ok := c.Get(readOnlyKey)
	readOnly, _ := value.(bool)
	return ok && readOnly
}

// stickyResponse renews the cookie just before the response headers leave,
// which is the last moment net/http still accepts a Set-Cookie.
type stickyResponse struct {
	gin.ResponseWriter
	renew func(status int)
	done  bool
}

func (w *stickyResponse) beforeWrite(status int) {
	if w.done {
		return
	}
	w.done = true
	w.renew(status)
}

func (w *stickyResponse) WriteHeader(code int) {
	w.beforeWrite(code)
	w.ResponseWriter.WriteHeader(code)
}

func (w *stickyResponse) Write(data []byte) (int, error) {
	w.beforeWrite(w.Status())
	return w.ResponseWriter.Write(data)
}

func (w *stickyResponse) WriteString(s string) (int, error) {
	w.beforeWrite(w.Status())
	return w.ResponseWriter.WriteString(s)
}

func (w *stickyResponse) WriteHeaderNow() {
	w.beforeWrite(w.Status())
	w.ResponseWriter.WriteHeaderNow()
}

func (w *stickyResponse) Flush() {
	w.beforeWrite(w.Status())
	w.ResponseWriter.Flush()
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
