// Package clock gives the current time of a request. E2E environments may
// freeze it with a header, so date-dependent output is deterministic.
package clock

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

// FixedNowHeader carries the frozen request time when fixed dates are allowed.
const FixedNowHeader = "x-e2e-fixed-now"

type contextKey struct{}

// Now returns the time of the request: the fixed one when the middleware set
// it, the real time otherwise.
func Now(ctx context.Context) time.Time {
	if fixed, ok := ctx.Value(contextKey{}).(time.Time); ok {
		return fixed
	}
	return time.Now()
}

// WithFixed returns a context whose clock stands still at the given time.
func WithFixed(ctx context.Context, now time.Time) context.Context {
	return context.WithValue(ctx, contextKey{}, now)
}

// Middleware fixes the request clock from the header, only when allowed
// (E2E_ALLOW_FIXED_NOW=true). An invalid or missing header keeps real time.
func Middleware(allowFixedNow bool) gin.HandlerFunc {
	if !allowFixedNow {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if fixed, ok := parseDate(c.Request.Header.Get(FixedNowHeader)); ok {
			c.Request = c.Request.WithContext(WithFixed(c.Request.Context(), fixed))
		}
		c.Next()
	}
}

// ISO layouts accepted for a fixed time: with a zone the instant
// is exact, a date alone is UTC, a date and time without a zone is local.
var zonedLayouts = []string{time.RFC3339Nano, "2006-01-02T15:04Z07:00", "2006-01-02"}

var localLayouts = []string{"2006-01-02T15:04:05.999999999", "2006-01-02T15:04"}

func parseDate(value string) (time.Time, bool) {
	if value == "" {
		return time.Time{}, false
	}
	for _, layout := range zonedLayouts {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}
	for _, layout := range localLayouts {
		if parsed, err := time.ParseInLocation(layout, value, time.Local); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}
