package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
)

const testAuthSecret = "a-test-secret-of-at-least-32-bytes-long"

func configOf(values map[string]string) config.Config {
	return config.FromEnv(func(key string) string { return values[key] })
}

// A cookie issued by SignIn authenticates the caller on a User route of the
// server; a tampered, foreign or missing cookie leaves the caller anonymous.
func TestRouterAuthenticatesTheSessionCookie(t *testing.T) {
	logtest.Start(t)
	shared := dbtest.Shared(t)
	cfg := configOf(map[string]string{
		"DATABASE_URL": shared.URL, "WEB_DIR": t.TempDir(),
		"AUTH_SECRET": testAuthSecret, "AUTH_URL": "https://ekartoteka.example.com",
	})
	parts, err := buildParts(cfg, shared.DB, newShared())
	require.NoError(t, err)
	parts.Register = func(r *httpx.Router) {
		r.Get(httpx.User, "/api/test/whoami", func(c *gin.Context) {
			identity, _ := httpx.Session(c.Request.Context())
			c.JSON(http.StatusOK, identity)
		})
	}
	router := NewRouter(cfg, shared.DB, parts, Telemetry{})

	// The auth domain signs users in with a manager built from the same settings.
	sessions, err := newSessions(cfg, logging.New("session"))
	require.NoError(t, err)
	signIn := func(manager *session.Manager, id session.Identity) *http.Cookie {
		recorder := httptest.NewRecorder()
		_, err := manager.SignIn(recorder, id)
		require.NoError(t, err)
		return recorder.Result().Cookies()[0]
	}
	cookie := signIn(sessions, session.Identity{UserID: "user-1"})
	forced := signIn(sessions, session.Identity{UserID: "user-2", MustChangePassword: true})
	require.Equal(t, "__Host-ekartoteka_session", cookie.Name, "cookie %+v", cookie)
	require.True(t, cookie.Secure, "cookie %+v", cookie)
	require.True(t, cookie.HttpOnly, "cookie %+v", cookie)
	otherSecret, err := session.New(session.Config{Secret: strings.Repeat("x", 32), PublicURL: cfg.AuthURL})
	require.NoError(t, err)
	foreign := signIn(otherSecret, session.Identity{UserID: "user-1"})
	tampered := []byte(cookie.Value)
	tampered[len(tampered)-5] ^= 1

	cases := []struct {
		name   string
		header string
		status int
		body   string
	}{
		{"cookie of a sign-in", cookie.Name + "=" + cookie.Value, 200, `{"UserID":"user-1","MustChangePassword":false}`},
		// The router knows the flag of the token: it holds such a caller back.
		{"account that must change its password", forced.Name + "=" + forced.Value, 403, `{"code":"password-change-required","message":"Password change required"}`},
		{"no cookie", "", 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"tampered cookie", cookie.Name + "=" + string(tampered), 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"cookie of another secret", cookie.Name + "=" + foreign.Value, 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"token under the name of a plain deployment", "ekartoteka_session=" + cookie.Value, 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"token under the Auth.js cookie name", "authjs.session-token=" + cookie.Value, 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/api/test/whoami", nil)
			if c.header != "" {
				request.Header.Set("Cookie", c.header)
			}
			answer := httptest.NewRecorder()
			router.ServeHTTP(answer, request)
			assert.Equal(t, c.status, answer.Code, "got %d %s", answer.Code, answer.Body.String())
			assert.JSONEq(t, c.body, strings.TrimSpace(answer.Body.String()), "got %d %s", answer.Code, answer.Body.String())
			assert.Equal(t, 0, len(answer.Header().Values("Set-Cookie")), "reading a session wrote a cookie: %v", answer.Header().Values("Set-Cookie"))
		})
	}
}

func TestSessionSettings(t *testing.T) {
	quiet := zap.NewNop()
	cases := []struct {
		name string
		env  map[string]string
		want error
	}{
		{"production, complete", map[string]string{"APP_ENV": "production", "AUTH_SECRET": testAuthSecret, "AUTH_URL": "https://x.example"}, nil},
		{"production, no secret", map[string]string{"APP_ENV": "production", "AUTH_URL": "https://x.example"}, errWeakSecret},
		{"production, 31 byte secret", map[string]string{"APP_ENV": "production", "AUTH_SECRET": strings.Repeat("s", 31), "AUTH_URL": "https://x.example"}, errWeakSecret},
		{"production, 32 byte secret", map[string]string{"APP_ENV": "production", "AUTH_SECRET": strings.Repeat("s", 32), "AUTH_URL": "https://x.example"}, nil},
		{"production, the legacy variable names", map[string]string{"APP_ENV": "production", "NEXTAUTH_SECRET": testAuthSecret, "NEXTAUTH_URL": "https://x.example"}, errWeakSecret},
		{"production, no public URL", map[string]string{"APP_ENV": "production", "AUTH_SECRET": testAuthSecret}, errNoPublicURL},
		{"development, nothing set", map[string]string{"APP_ENV": "development"}, nil},
		{"development, short secret", map[string]string{"APP_ENV": "development", "AUTH_SECRET": "short"}, nil},
		{"unset environment", map[string]string{}, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := configOf(c.env)
			err := checkSessionSettings(cfg)
			assert.True(t, errors.Is(err, c.want), "checkSessionSettings = %v", err)
			sessions, err := newSessions(cfg, quiet)
			assert.True(t, errors.Is(err, c.want), "newSessions = %v, %v", sessions, err)
			assert.Equal(t, (sessions != nil), (err == nil), "newSessions = %v, %v", sessions, err)
		})
	}
	_, err := newSessions(configOf(map[string]string{"AUTH_SECRET": testAuthSecret, "AUTH_URL": "not a url"}), quiet)
	assert.NotNil(t, err, "a malformed AUTH_URL was accepted")
}

// Without AUTH_URL a development server answers on localhost; without
// AUTH_SECRET it makes one up and says so.
func TestDevelopmentDefaults(t *testing.T) {
	capture := logtest.Start(t)
	cfg := configOf(map[string]string{"PORT": "3020"})
	first, err := newSessions(cfg, logging.New("session"))
	require.NoError(t, err)
	assert.Equal(t, "http://localhost:3020", first.Origin(), "origin %q, cookie %q", first.Origin(), first.CookieName())
	assert.Equal(t, "ekartoteka_session", first.CookieName(), "origin %q, cookie %q", first.Origin(), first.CookieName())
	warnings := capture.Find(t, "AUTH_SECRET is not set: using a temporary secret, sessions end when the server restarts")
	assert.Equal(t, 1, len(warnings), "log: %s", capture.String())
	assert.Equal(t, "warn", warnings[0]["level"], "log: %s", capture.String())
	second, err := newSessions(cfg, logging.New("session"))
	require.NoError(t, err)
	recorder := httptest.NewRecorder()
	_, err = first.SignIn(recorder, session.Identity{UserID: "user-1"})
	require.NoError(t, err)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(recorder.Result().Cookies()[0])
	_, ok := first.Read(request)
	assert.True(t, ok, "the temporary secret does not read its own cookie")
	_, ok = second.Read(request)
	assert.False(t, ok, "two temporary secrets are the same")
}

// A production server without a real secret does not start.
func TestServeRefusesWeakProductionSettings(t *testing.T) {
	err := Serve(t.Context(), configOf(map[string]string{"APP_ENV": "production", "AUTH_URL": "https://x.example"}))
	assert.True(t, errors.Is(err, errWeakSecret), "Serve = %v", err)
}
