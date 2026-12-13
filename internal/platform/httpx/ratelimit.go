package httpx

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

// rateLimiter owns one token bucket per key, created lazily. Buckets
// idle longer than the TTL are dropped so the map cannot grow without
// bound under key rotation.
type rateLimiter struct {
	mu        sync.Mutex
	limit     rate.Limit
	burst     int
	ttl       time.Duration
	buckets   map[string]*rateBucket
	lastSweep time.Time
}

type rateBucket struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

func newRateLimiter(perMinute, burst int) *rateLimiter {
	return &rateLimiter{
		limit:   rate.Every(time.Minute / time.Duration(perMinute)),
		burst:   burst,
		ttl:     10 * time.Minute,
		buckets: map[string]*rateBucket{},
	}
}

func (l *rateLimiter) allow(key string) bool {
	now := time.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.lastSweep) > l.ttl {
		for name, bucket := range l.buckets {
			if now.Sub(bucket.lastSeen) > l.ttl {
				delete(l.buckets, name)
			}
		}
		l.lastSweep = now
	}
	bucket, ok := l.buckets[key]
	if !ok {
		bucket = &rateBucket{limiter: rate.NewLimiter(l.limit, l.burst)}
		l.buckets[key] = bucket
	}
	bucket.lastSeen = now
	return bucket.limiter.Allow()
}

const (
	// rateLimitBodyBytes bounds how much of a JSON body the limiter
	// peeks at when a per-account key is requested.
	rateLimitBodyBytes = 64 << 10
	rateLimitMessage   = "Too many requests"
)

// RateLimitResult is the outcome of a limited request.
type RateLimitResult struct {
	Limited bool
}

// RateLimit returns middleware that refuses requests over
// perMinute (burst) per key. Keys are the client IP plus, when
// bodyField is not empty, the lower-cased value of that JSON string
// field (the account e-mail), so rotating addresses does not reset
// the per-account budget and one account's traffic does not exhaust
// another's. Bodies are peeked at (bounded) and restored untouched.
func RateLimit(perMinute, burst int, bodyField string) gin.HandlerFunc {
	byIP := newRateLimiter(perMinute, burst)
	byAccount := newRateLimiter(perMinute, burst)
	return func(c *gin.Context) {
		if !byIP.allow(c.ClientIP()) {
			WriteErrorCode(c.Writer, http.StatusTooManyRequests, rateLimitMessage, CodeFailed)
			c.Abort()
			return
		}
		if bodyField != "" {
			if account := peekBodyField(c, bodyField); account != "" {
				if !byAccount.allow(strings.ToLower(account)) {
					WriteErrorCode(c.Writer, http.StatusTooManyRequests, rateLimitMessage, CodeFailed)
					c.Abort()
					return
				}
			}
		}
		c.Next()
	}
}

func peekBodyField(c *gin.Context, field string) string {
	if c.Request.Body == nil || !strings.Contains(c.Request.Header.Get("Content-Type"), "application/json") {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, rateLimitBodyBytes))
	if err != nil && len(raw) == 0 {
		return ""
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(raw))
	c.Request.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(raw)), nil
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		return ""
	}
	var value string
	if err := json.Unmarshal(body[field], &value); err != nil {
		return ""
	}
	return strings.TrimSpace(value)
}
