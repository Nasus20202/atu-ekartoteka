package app

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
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
	if err != nil {
		t.Fatal(err)
	}
	parts.Register = func(r *httpx.Router) {
		r.Get(httpx.User, "/api/test/whoami", func(c *gin.Context) {
			identity, _ := httpx.Session(c.Request.Context())
			c.JSON(http.StatusOK, identity)
		})
	}
	router := NewRouter(cfg, shared.DB, parts, Telemetry{})

	// The auth domain signs users in with a manager built from the same settings.
	sessions, err := newSessions(cfg, logging.New("session"))
	if err != nil {
		t.Fatal(err)
	}
	signIn := func(manager *session.Manager, id session.Identity) *http.Cookie {
		recorder := httptest.NewRecorder()
		if _, err := manager.SignIn(recorder, id); err != nil {
			t.Fatal(err)
		}
		return recorder.Result().Cookies()[0]
	}
	cookie := signIn(sessions, session.Identity{UserID: "user-1"})
	forced := signIn(sessions, session.Identity{UserID: "user-2", MustChangePassword: true})
	if cookie.Name != "__Host-ekartoteka_session" || !cookie.Secure || !cookie.HttpOnly {
		t.Fatalf("cookie %+v", cookie)
	}
	otherSecret, err := session.New(session.Config{Secret: strings.Repeat("x", 32), PublicURL: cfg.AuthURL})
	if err != nil {
		t.Fatal(err)
	}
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
			if answer.Code != c.status || !httpxtest.JSONEqual(strings.TrimSpace(answer.Body.String()), c.body) {
				t.Errorf("got %d %s", answer.Code, answer.Body.String())
			}
			if len(answer.Header().Values("Set-Cookie")) != 0 {
				t.Errorf("reading a session wrote a cookie: %v", answer.Header().Values("Set-Cookie"))
			}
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
			if err := checkSessionSettings(cfg); !errors.Is(err, c.want) {
				t.Errorf("checkSessionSettings = %v", err)
			}
			sessions, err := newSessions(cfg, quiet)
			if !errors.Is(err, c.want) || (err == nil) != (sessions != nil) {
				t.Errorf("newSessions = %v, %v", sessions, err)
			}
		})
	}
	if _, err := newSessions(configOf(map[string]string{"AUTH_SECRET": testAuthSecret, "AUTH_URL": "not a url"}), quiet); err == nil {
		t.Error("a malformed AUTH_URL was accepted")
	}
}

// Without AUTH_URL a development server answers on localhost; without
// AUTH_SECRET it makes one up and says so.
func TestDevelopmentDefaults(t *testing.T) {
	capture := logtest.Start(t)
	cfg := configOf(map[string]string{"PORT": "3020"})
	first, err := newSessions(cfg, logging.New("session"))
	if err != nil {
		t.Fatal(err)
	}
	if first.Origin() != "http://localhost:3020" || first.CookieName() != "ekartoteka_session" {
		t.Errorf("origin %q, cookie %q", first.Origin(), first.CookieName())
	}
	warnings := capture.Find(t, "AUTH_SECRET is not set: using a temporary secret, sessions end when the server restarts")
	if len(warnings) != 1 || warnings[0]["level"] != "warn" {
		t.Errorf("log: %s", capture.String())
	}
	second, err := newSessions(cfg, logging.New("session"))
	if err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	if _, err := first.SignIn(recorder, session.Identity{UserID: "user-1"}); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.AddCookie(recorder.Result().Cookies()[0])
	if _, ok := first.Read(request); !ok {
		t.Error("the temporary secret does not read its own cookie")
	}
	if _, ok := second.Read(request); ok {
		t.Error("two temporary secrets are the same")
	}
}

// A production server without a real secret does not start.
func TestServeRefusesWeakProductionSettings(t *testing.T) {
	err := Serve(t.Context(), configOf(map[string]string{"APP_ENV": "production", "AUTH_URL": "https://x.example"}))
	if !errors.Is(err, errWeakSecret) {
		t.Errorf("Serve = %v", err)
	}
}
