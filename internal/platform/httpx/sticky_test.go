package httpx_test

import (
	"io"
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
	engine.POST("/mutate", func(c *gin.Context) { c.JSON(http.StatusCreated, gin.H{"ok": true}) })
	engine.POST("/mutate-empty", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	engine.POST("/read", httpx.ReadOnly, func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) })
	engine.POST("/fail", func(c *gin.Context) { httpx.WriteError(c, http.StatusBadRequest, "no") })
	engine.GET("/read", func(c *gin.Context) {
		if database.StickyWriter(c.Request.Context()) {
			c.String(http.StatusOK, "writer")
			return
		}
		c.String(http.StatusOK, "reader")
	})
	return engine
}

func stickyCookieOf(t *testing.T, cookies []*http.Cookie) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == httpx.StickyCookieName {
			return cookie
		}
	}
	return nil
}

func TestStickyWriterSetsCookieAfterMutationAndMarksReads(t *testing.T) {
	t.Parallel()
	key := []byte("test-signing-key")
	engine := stickyEngine(key, time.Minute)

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mutate", nil))
	require.Equal(t, http.StatusCreated, recorder.Code, "mutate status %d", recorder.Code)
	sticky := stickyCookieOf(t, recorder.Result().Cookies())
	require.NotNil(t, sticky, "no sticky cookie in %v", recorder.Result().Cookies())
	require.NotEmpty(t, sticky.Value, "no sticky cookie in %v", recorder.Result().Cookies())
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

// A recorder keeps the header map in memory and accepts a Set-Cookie written
// after the body; a real server sends the headers together with the body and
// drops it. Only the real server proves the cookie reaches the browser.
func TestStickyWriterSetsCookieOnResponsesWithABody(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(stickyEngine([]byte("test-signing-key"), time.Minute))
	t.Cleanup(server.Close)

	for name, path := range map[string]string{
		"json body": "/mutate",
		"no body":   "/mutate-empty",
	} {
		t.Run(name, func(t *testing.T) {
			response, err := http.Post(server.URL+path, "application/json", nil)
			require.NoError(t, err, "POST %s", path)
			t.Cleanup(func() { _ = response.Body.Close() })
			_, err = io.Copy(io.Discard, response.Body)
			require.NoError(t, err, "read POST %s body", path)
			sticky := stickyCookieOf(t, response.Cookies())
			require.NotNil(t, sticky, "POST %s: no sticky cookie in %v", path, response.Cookies())
			assert.NotEmpty(t, sticky.Value, "POST %s: empty sticky cookie", path)
		})
	}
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
	foreign := stickyCookieOf(t, recorder.Result().Cookies())
	require.NotNil(t, foreign, "no sticky cookie in %v", recorder.Result().Cookies())

	recorder = httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/read", nil)
	request.AddCookie(foreign)
	engine.ServeHTTP(recorder, request)
	assert.Equal(t, "reader", recorder.Body.String(), "foreign-signed cookie: read = %q, want reader", recorder.Body.String())
}

func TestStickyWriterDoesNotSetCookieOnReadsReadOnlyRoutesAndFailures(t *testing.T) {
	t.Parallel()
	engine := stickyEngine([]byte("k"), time.Minute)
	for _, tc := range []struct {
		name, method, path string
		status             int
	}{
		{"a read", http.MethodGet, "/read", http.StatusOK},
		{"a read-only route", http.MethodPost, "/read", http.StatusOK},
		{"a refused mutation", http.MethodPost, "/fail", http.StatusBadRequest},
	} {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		require.Equal(t, tc.status, recorder.Code, "%s: status %d", tc.name, recorder.Code)
		assert.Nil(t, stickyCookieOf(t, recorder.Result().Cookies()), "%s: %s %s set a sticky cookie", tc.name, tc.method, tc.path)
	}
}
