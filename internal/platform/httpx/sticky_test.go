package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func stickyEngine(key []byte, window time.Duration) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpx.StickyWriter(key, window, false))
	engine.POST("/mutate", func(c *gin.Context) { c.Status(http.StatusCreated) })
	engine.GET("/read", func(c *gin.Context) {
		if database.StickyWriter(c.Request.Context()) {
			c.String(http.StatusOK, "writer")
			return
		}
		c.String(http.StatusOK, "reader")
	})
	return engine
}

func TestStickyWriterSetsCookieAfterMutationAndMarksReads(t *testing.T) {
	t.Parallel()
	key := []byte("test-signing-key")
	engine := stickyEngine(key, time.Minute)

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mutate", nil))
	require.Equal(t, http.StatusCreated, recorder.Code, "mutate status %d", recorder.Code)
	cookies := recorder.Result().Cookies()
	var sticky *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == httpx.StickyCookieName {
			sticky = cookie
		}
	}
	require.NotNil(t, sticky, "no sticky cookie in %v", cookies)
	require.NotEqual(t, "", sticky.Value, "no sticky cookie in %v", cookies)
	assert.True(t, sticky.HttpOnly, "cookie = %+v", sticky)
	assert.Equal(t, "/", sticky.Path, "cookie = %+v", sticky)

	recorder = httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/read", nil)
	request.AddCookie(sticky)
	engine.ServeHTTP(recorder, request)
	assert.Equal(t, "writer", recorder.Body.String(), "sticky read = %q, want writer", recorder.Body.String())

	recorder = httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/read", nil))
	assert.Equal(t, "reader", recorder.Body.String(), "unsticky read = %q, want reader", recorder.Body.String())
}

func TestStickyWriterIgnoresForeignAndExpiredCookies(t *testing.T) {
	t.Parallel()
	key := []byte("test-signing-key")
	engine := stickyEngine(key, time.Minute)

	for name, value := range map[string]string{
		"garbage":  "x.y.z",
		"foreign":  strings.Replace(httpx.StickyCookieName, "x", "y", 1),
		"tampered": "ekartoteka-sticky-writer-v1.9999999999.00",
	} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/read", nil)
		request.AddCookie(&http.Cookie{Name: httpx.StickyCookieName, Value: value}) // nosemgrep: go.lang.security.audit.net.cookie-missing-httponly.cookie-missing-httponly,go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- client-side request cookie in a test
		engine.ServeHTTP(recorder, request)
		assert.Equal(t, "reader", recorder.Body.String(), "%s: read = %q, want reader", name, recorder.Body.String())
	}

	// A mutation with the wrong key does not help another instance.
	other := stickyEngine([]byte("another-key"), time.Minute)
	recorder := httptest.NewRecorder()
	other.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mutate", nil))
	foreign := recorder.Result().Cookies()[0]

	recorder = httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/read", nil)
	request.AddCookie(foreign)
	engine.ServeHTTP(recorder, request)
	assert.Equal(t, "reader", recorder.Body.String(), "foreign-signed cookie: read = %q, want reader", recorder.Body.String())
}

func TestStickyWriterDoesNotSetCookieOnReadsOrFailures(t *testing.T) {
	t.Parallel()
	engine := stickyEngine([]byte("k"), time.Minute)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/read"},
		{http.MethodPost, "/read"},
	} {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		for _, cookie := range recorder.Result().Cookies() {
			assert.NotEqual(t, httpx.StickyCookieName, cookie.Name, "%s %s set a sticky cookie", tc.method, tc.path)
		}
	}
}
