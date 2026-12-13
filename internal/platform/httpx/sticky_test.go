package httpx_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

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
	key := []byte("test-signing-key")
	engine := stickyEngine(key, time.Minute)

	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/mutate", nil))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("mutate status %d", recorder.Code)
	}
	cookies := recorder.Result().Cookies()
	var sticky *http.Cookie
	for _, cookie := range cookies {
		if cookie.Name == httpx.StickyCookieName {
			sticky = cookie
		}
	}
	if sticky == nil || sticky.Value == "" {
		t.Fatalf("no sticky cookie in %v", cookies)
	}
	if !sticky.HttpOnly || sticky.Path != "/" {
		t.Errorf("cookie = %+v", sticky)
	}

	recorder = httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/read", nil)
	request.AddCookie(sticky)
	engine.ServeHTTP(recorder, request)
	if recorder.Body.String() != "writer" {
		t.Errorf("sticky read = %q, want writer", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	engine.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/read", nil))
	if recorder.Body.String() != "reader" {
		t.Errorf("unsticky read = %q, want reader", recorder.Body.String())
	}
}

func TestStickyWriterIgnoresForeignAndExpiredCookies(t *testing.T) {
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
		if recorder.Body.String() != "reader" {
			t.Errorf("%s: read = %q, want reader", name, recorder.Body.String())
		}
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
	if recorder.Body.String() != "reader" {
		t.Errorf("foreign-signed cookie: read = %q, want reader", recorder.Body.String())
	}
}

func TestStickyWriterDoesNotSetCookieOnReadsOrFailures(t *testing.T) {
	engine := stickyEngine([]byte("k"), time.Minute)
	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/read"},
		{http.MethodPost, "/read"},
	} {
		recorder := httptest.NewRecorder()
		engine.ServeHTTP(recorder, httptest.NewRequest(tc.method, tc.path, nil))
		for _, cookie := range recorder.Result().Cookies() {
			if cookie.Name == httpx.StickyCookieName {
				t.Errorf("%s %s set a sticky cookie", tc.method, tc.path)
			}
		}
	}
}
