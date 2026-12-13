package clock

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

const fixedNow = "2024-12-15T12:00:00Z"

func requestNow(t *testing.T, allow bool, header string) time.Time {
	t.Helper()
	var got time.Time
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(Middleware(allow))
	engine.GET("/", func(c *gin.Context) {
		got = Now(c.Request.Context())
	})
	handler := engine
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if header != "" {
		request.Header.Set(FixedNowHeader, header)
	}
	handler.ServeHTTP(httptest.NewRecorder(), request)
	return got
}

func isRealTime(now time.Time) bool {
	return time.Since(now).Abs() < time.Minute
}

func TestMiddleware(t *testing.T) {
	t.Parallel()
	fixed, _ := time.Parse(time.RFC3339, fixedNow)

	got := requestNow(t, false, fixedNow)
	assert.True(t, isRealTime(got), "header must be ignored when fixed dates are not allowed: %v", got)
	got = requestNow(t, true, fixedNow)
	assert.True(t, got.Equal(fixed), "header date when allowed: %v", got)
	got = requestNow(t, true, "not-a-date")
	assert.True(t, isRealTime(got), "invalid header falls back to the real date: %v", got)
	got = requestNow(t, true, "")
	assert.True(t, isRealTime(got), "missing header falls back to the real date: %v", got)
}

func TestParseDate(t *testing.T) {
	t.Parallel()
	cases := map[string]time.Time{
		"2024-12-15T12:00:00Z":      time.Date(2024, 12, 15, 12, 0, 0, 0, time.UTC),
		"2024-12-15T12:00:00.250Z":  time.Date(2024, 12, 15, 12, 0, 0, 250e6, time.UTC),
		"2024-12-15T13:00:00+01:00": time.Date(2024, 12, 15, 12, 0, 0, 0, time.UTC),
		"2024-12-15":                time.Date(2024, 12, 15, 0, 0, 0, 0, time.UTC),
		"2024-12-15T12:00":          time.Date(2024, 12, 15, 12, 0, 0, 0, time.Local),
	}
	for value, want := range cases {
		got, ok := parseDate(value)
		assert.True(t, ok, "parseDate(%q) = %v %v, want %v", value, got, ok, want)
		assert.True(t, got.Equal(want), "parseDate(%q) = %v %v, want %v", value, got, ok, want)
	}
}

func TestWithFixed(t *testing.T) {
	t.Parallel()
	fixed := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	got := Now(WithFixed(context.Background(), fixed))
	assert.True(t, got.Equal(fixed), "Now = %v", got)
	got = Now(context.Background())
	assert.True(t, isRealTime(got), "Now without a fixed clock = %v", got)
}
