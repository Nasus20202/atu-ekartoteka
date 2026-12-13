package clock

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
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
	fixed, _ := time.Parse(time.RFC3339, fixedNow)

	if got := requestNow(t, false, fixedNow); !isRealTime(got) {
		t.Errorf("header must be ignored when fixed dates are not allowed: %v", got)
	}
	if got := requestNow(t, true, fixedNow); !got.Equal(fixed) {
		t.Errorf("header date when allowed: %v", got)
	}
	if got := requestNow(t, true, "not-a-date"); !isRealTime(got) {
		t.Errorf("invalid header falls back to the real date: %v", got)
	}
	if got := requestNow(t, true, ""); !isRealTime(got) {
		t.Errorf("missing header falls back to the real date: %v", got)
	}
}

func TestParseDate(t *testing.T) {
	cases := map[string]time.Time{
		"2024-12-15T12:00:00Z":      time.Date(2024, 12, 15, 12, 0, 0, 0, time.UTC),
		"2024-12-15T12:00:00.250Z":  time.Date(2024, 12, 15, 12, 0, 0, 250e6, time.UTC),
		"2024-12-15T13:00:00+01:00": time.Date(2024, 12, 15, 12, 0, 0, 0, time.UTC),
		"2024-12-15":                time.Date(2024, 12, 15, 0, 0, 0, 0, time.UTC),
		"2024-12-15T12:00":          time.Date(2024, 12, 15, 12, 0, 0, 0, time.Local),
	}
	for value, want := range cases {
		got, ok := parseDate(value)
		if !ok || !got.Equal(want) {
			t.Errorf("parseDate(%q) = %v %v, want %v", value, got, ok, want)
		}
	}
}

func TestWithFixed(t *testing.T) {
	fixed := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	if got := Now(WithFixed(context.Background(), fixed)); !got.Equal(fixed) {
		t.Errorf("Now = %v", got)
	}
	if got := Now(context.Background()); !isRealTime(got) {
		t.Errorf("Now without a fixed clock = %v", got)
	}
}
