package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/gateway"
	authstore "github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	httpapi "github.com/nasus20202/atu-ekartoteka/internal/auth/httpapi"
)

type sessionAuthenticator struct{ mgr *session.Manager }

func (a sessionAuthenticator) Authenticate(r *http.Request) (httpx.Identity, bool) {
	s, ok := a.mgr.Read(r)
	if !ok {
		return httpx.Identity{}, false
	}
	return httpx.Identity{UserID: s.UserID, MustChangePassword: s.MustChangePassword}, true
}

type noopMetrics struct{}

func (noopMetrics) RecordLogin(context.Context, telemetry.AuthProvider, telemetry.AuthResult, telemetry.LoginFailureReason) {
}
func (noopMetrics) RecordRegistration(context.Context, telemetry.AuthProvider, telemetry.AuthResult) {
}
func (noopMetrics) RecordPasswordReset(context.Context, telemetry.AuthResult)     {}
func (noopMetrics) RecordEmailVerification(context.Context, telemetry.AuthResult) {}

func setupAuthHandlers(t *testing.T, googleClient ...usecase.GoogleClient) http.Handler {
	router, _ := setupAuthHandlersFull(t, "http://localhost:3000", googleClient...)
	return router
}

func setupAuthHandlersFull(t *testing.T, publicURL string, googleClient ...usecase.GoogleClient) (http.Handler, *database.DB) {
	t.Helper()
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	hash, err := auth.HashPassword("AdminPassword123!")
	require.NoError(t, err)
	now := time.Now().UTC()
	_, err = db.Writer().Exec(context.Background(),
		`INSERT INTO public."User" (id, email, password, name, role, status, "createdAt", "updatedAt", "emailVerified", "authMethod", "mustChangePassword")
		 VALUES ('user-1', 'tenant@handlers.test', $1, 'Jan Kowalski', 'TENANT', 'APPROVED', $2, $2, true, 'CREDENTIALS', false)`,
		hash, now)
	require.NoError(t, err)
	sessions, err := session.New(session.Config{
		Secret:    "test-secret-for-handlers-32-bytes!!",
		PublicURL: publicURL,
	})
	require.NoError(t, err)
	service := &usecase.Service{
		Users:     userstore.NewUsers(db),
		Tokens:    authstore.NewTokens(db),
		Mail:      email.NewService(email.Config{}, zap.NewNop()),
		Turnstile: gateway.NewTurnstile(gateway.Config{}, zap.NewNop()),
		Google: func() usecase.GoogleClient {
			if len(googleClient) > 0 {
				return googleClient[0]
			}
			return nil
		}(),
		Metrics: noopMetrics{},
		Logger:  func(string) *zap.Logger { return zap.NewNop() },
		Now:     time.Now,
		Later:   func(ctx context.Context, task func(context.Context)) { task(ctx) },
	}
	router := httpx.NewRouter(sessionAuthenticator{sessions}, httpx.DenyAdminChecker{}, zap.NewNop())
	httpapi.Register(router, httpapi.Deps{
		Service:  service,
		Sessions: sessions,
		Logger:   func(string) *zap.Logger { return zap.NewNop() },
	})
	return router, db
}

func doAuth(t *testing.T, router http.Handler, method, path, cookie, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestAuthHandlersEndToEnd(t *testing.T) {
	router := setupAuthHandlers(t)

	rec := doAuth(t, router, http.MethodGet, "/api/auth/session", "", "")
	require.Equal(t, 200, rec.Code, "anonymous session: %d %s", rec.Code, rec.Body.String())
	require.Equal(t, "null", rec.Body.String(), "anonymous session: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"WrongPassword1!"}`)
	require.Equal(t, http.StatusUnauthorized, rec.Code, "wrong password: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"ghost@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusUnauthorized, rec.Code, "unknown user: %d", rec.Code)
	rec = doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{`)
	require.Equal(t, http.StatusUnauthorized, rec.Code, "malformed login: %d", rec.Code)

	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusOK, login.Code, "login: %d %s", login.Code, login.Body.String())
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	require.NotEqual(t, "", cookie, "login set no cookie")

	rec = doAuth(t, router, http.MethodGet, "/api/auth/session", cookie, "")
	require.Equal(t, 200, rec.Code, "session read: %d %s", rec.Code, rec.Body.String())
	require.True(t, strings.Contains(rec.Body.String(), `"user":{"id":"user-1"`), "session read: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodPost, "/api/auth/session", cookie, "")
	require.Equal(t, http.StatusOK, rec.Code, "session refresh: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodGet, "/api/account/me", cookie, "")
	require.Equal(t, 200, rec.Code, "me: %d %s", rec.Code, rec.Body.String())
	require.True(t, strings.Contains(rec.Body.String(), "tenant@handlers.test"), "me: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodGet, "/api/account/me", "", "")
	require.Equal(t, http.StatusUnauthorized, rec.Code, "anonymous me: %d", rec.Code)
	rec = doAuth(t, router, http.MethodPatch, "/api/account/profile", cookie, `{"name":"Janusz Kowalski"}`)
	require.Equal(t, http.StatusOK, rec.Code, "profile patch: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodPost, "/api/account/verification", cookie, "")
	require.Less(t, rec.Code, 500, "verification resend for verified user: %d %s", rec.Code, rec.Body.String())
	rec = doAuth(t, router, http.MethodPost, "/api/auth/logout", cookie, "")
	require.Equal(t, http.StatusNoContent, rec.Code, "logout: %d", rec.Code)
}

func TestAuthPublicForms(t *testing.T) {
	router := setupAuthHandlers(t)

	register := doAuth(t, router, http.MethodPost, "/api/auth/register", "", `{"email":"new@handlers.test","password":"AdminPassword123!","name":"Nowy Użytkownik"}`)
	require.Equal(t, 200, register.Code, "register: %d %s", register.Code, register.Body.String())
	require.True(t, strings.Contains(register.Body.String(), `"ok":true`), "register: %d %s", register.Code, register.Body.String())
	duplicate := doAuth(t, router, http.MethodPost, "/api/auth/register", "", `{"email":"new@handlers.test","password":"AdminPassword123!","name":"Nowy"}`)
	require.Equal(t, 200, duplicate.Code, "duplicate register: %d %s", duplicate.Code, duplicate.Body.String())
	require.True(t, strings.Contains(duplicate.Body.String(), `"ok":false`), "duplicate register: %d %s", duplicate.Code, duplicate.Body.String())
	forgot := doAuth(t, router, http.MethodPost, "/api/auth/password/forgot", "", `{"email":"tenant@handlers.test"}`)
	require.Equal(t, 200, forgot.Code, "forgot: %d %s", forgot.Code, forgot.Body.String())
	require.True(t, strings.Contains(forgot.Body.String(), `"ok":true`), "forgot: %d %s", forgot.Code, forgot.Body.String())
	ghost := doAuth(t, router, http.MethodPost, "/api/auth/password/forgot", "", `{"email":"ghost@handlers.test"}`)
	require.Equal(t, 200, ghost.Code, "forgot unknown must look identical: %d %s", ghost.Code, ghost.Body.String())
	require.True(t, strings.Contains(ghost.Body.String(), `"ok":true`), "forgot unknown must look identical: %d %s", ghost.Code, ghost.Body.String())
	reset := doAuth(t, router, http.MethodPost, "/api/auth/password/reset", "", `{"token":"bogus","password":"AdminPassword123!"}`)
	require.Equal(t, 200, reset.Code, "reset bogus token: %d %s", reset.Code, reset.Body.String())
	require.True(t, strings.Contains(reset.Body.String(), `"ok":false`), "reset bogus token: %d %s", reset.Code, reset.Body.String())
	verify := doAuth(t, router, http.MethodPost, "/api/auth/email/verify", "", `{"token":"bogus"}`)
	require.Equal(t, 200, verify.Code, "verify bogus token: %d %s", verify.Code, verify.Body.String())
	require.True(t, strings.Contains(verify.Body.String(), `"ok":false`), "verify bogus token: %d %s", verify.Code, verify.Body.String())
	rec := doAuth(t, router, http.MethodGet, "/api/auth/google", "", "")
	require.Equal(t, http.StatusNotFound, rec.Code, "google disabled: %d", rec.Code)
	rec = doAuth(t, router, http.MethodGet, "/api/auth/callback/google?code=x&state=y", "", "")
	require.Less(t, rec.Code, 500, "google callback without flow: %d", rec.Code)
}

type fakeGoogleClient struct {
	state       string
	urlErr      error
	identity    auth.GoogleIdentity
	exchangeErr error
}

func (f *fakeGoogleClient) AuthCodeURL(_ context.Context, state, _, _ string) (string, error) {
	f.state = state
	if f.urlErr != nil {
		return "", f.urlErr
	}
	return "https://accounts.google.com/authorize?state=" + state, nil
}

func (f *fakeGoogleClient) Exchange(context.Context, string, string, string) (auth.GoogleIdentity, error) {
	return f.identity, f.exchangeErr
}

var errBoom = errors.New("boom")

func strp(s string) *string { return &s }

func TestGoogleHandlersWithEnabledClient(t *testing.T) {
	yes := true
	fake := &fakeGoogleClient{identity: auth.GoogleIdentity{Email: "tenant@handlers.test", EmailVerified: &yes, Name: strp("Jan")}}
	router := setupAuthHandlers(t, fake)

	failed := "/login?error=AccessDenied"
	start := doAuth(t, router, http.MethodGet, "/api/auth/google?callbackUrl=/votings", "", "")
	require.Equal(t, http.StatusFound, start.Code, "start: %d %q", start.Code, start.Header().Get("Location"))
	require.True(t, strings.Contains(start.Header().Get("Location"), "accounts.google.com/authorize"), "start: %d %q", start.Code, start.Header().Get("Location"))
	flowCookie := strings.SplitN(start.Header().Get("Set-Cookie"), ";", 2)[0]
	require.NotEqual(t, "", flowCookie, "start set no flow cookie")
	finish := func(path string) *httptest.ResponseRecorder {
		return doAuth(t, router, http.MethodGet, path, flowCookie, "")
	}
	rec := finish("/api/auth/callback/google?code=code-1&state=wrong")
	assert.Equal(t, http.StatusFound, rec.Code, "state mismatch: %d %q", rec.Code, rec.Header().Get("Location"))
	assert.Equal(t, failed, rec.Header().Get("Location"), "state mismatch: %d %q", rec.Code, rec.Header().Get("Location"))
	rec = finish("/api/auth/callback/google?error=access_denied&state=" + fake.state)
	assert.Equal(t, http.StatusFound, rec.Code, "google error param: %d %q", rec.Code, rec.Header().Get("Location"))
	assert.Equal(t, failed, rec.Header().Get("Location"), "google error param: %d %q", rec.Code, rec.Header().Get("Location"))
	ok := finish("/api/auth/callback/google?code=code-1&state=" + fake.state)
	assert.Equal(t, http.StatusFound, ok.Code, "finish success: %d %q", ok.Code, ok.Header().Get("Location"))
	assert.Equal(t, "/votings", ok.Header().Get("Location"), "finish success: %d %q", ok.Code, ok.Header().Get("Location"))
	assert.NotEqual(t, "", ok.Header().Get("Set-Cookie"), "finish success must set the session cookie")
	rec = doAuth(t, router, http.MethodGet, "/api/auth/callback/google?code=x&state=y", "", "")
	assert.Equal(t, http.StatusFound, rec.Code, "no flow cookie: %d %q", rec.Code, rec.Header().Get("Location"))
	assert.Equal(t, failed, rec.Header().Get("Location"), "no flow cookie: %d %q", rec.Code, rec.Header().Get("Location"))
}

func TestGoogleHandlersErrors(t *testing.T) {
	fake := &fakeGoogleClient{urlErr: errBoom}
	router := setupAuthHandlers(t, fake)
	rec := doAuth(t, router, http.MethodGet, "/api/auth/google", "", "")
	assert.Equal(t, http.StatusFound, rec.Code, "start error: %d %q", rec.Code, rec.Header().Get("Location"))
	assert.Equal(t, "/login?error=AccessDenied", rec.Header().Get("Location"), "start error: %d %q", rec.Code, rec.Header().Get("Location"))

	yes := true
	fake2 := &fakeGoogleClient{identity: auth.GoogleIdentity{Email: "tenant@handlers.test", EmailVerified: &yes}, exchangeErr: errBoom}
	router2 := setupAuthHandlers(t, fake2)
	start := doAuth(t, router2, http.MethodGet, "/api/auth/google", "", "")
	flowCookie := strings.SplitN(start.Header().Get("Set-Cookie"), ";", 2)[0]
	rec = doAuth(t, router2, http.MethodGet, "/api/auth/callback/google?code=x&state="+fake2.state, flowCookie, "")
	assert.Equal(t, http.StatusFound, rec.Code, "exchange error: %d %q", rec.Code, rec.Header().Get("Location"))
	assert.Equal(t, "/login?error=AccessDenied", rec.Header().Get("Location"), "exchange error: %d %q", rec.Code, rec.Header().Get("Location"))
}

func TestSessionRefreshFailurePaths(t *testing.T) {
	router := setupAuthHandlers(t)

	// Anonymous refresh answers the null session, like the read.
	rec := doAuth(t, router, http.MethodPost, "/api/auth/session", "", "")
	require.Equal(t, 200, rec.Code, "anonymous refresh: %d %s", rec.Code, rec.Body.String())
	require.Equal(t, "null", rec.Body.String(), "anonymous refresh: %d %s", rec.Code, rec.Body.String())

	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	require.NotEqual(t, "", cookie, "login set no cookie")

	cancelled := func(method, path, body string) *httptest.ResponseRecorder {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Cookie", cookie)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, req)
		return recorder
	}

	// The database re-read behind the refresh fails on a dead context.
	rec = cancelled(http.MethodPost, "/api/auth/session", "")
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "refresh on cancelled context: %d %s, want 500", rec.Code, rec.Body.String())
	// Sign-in fails the same way instead of leaking a refusal.
	rec = cancelled(http.MethodPost, "/api/auth/login", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "login on cancelled context: %d %s, want 500", rec.Code, rec.Body.String())
}

func TestMeAfterDeletionAndOnStoreFailure(t *testing.T) {
	router, db := setupAuthHandlersFull(t, "http://localhost:3000")
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusOK, login.Code, "login: %d %s", login.Code, login.Body.String())
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]

	_, err := db.Writer().Exec(context.Background(), `DELETE FROM "User" WHERE id = 'user-1'`)
	require.NoError(t, err)
	rec := doAuth(t, router, http.MethodGet, "/api/account/me", cookie, "")
	require.Equal(t, http.StatusUnauthorized, rec.Code, "me after deletion: %d %s, want 401", rec.Code, rec.Body.String())
}

func TestMePanicsOnStoreFailure(t *testing.T) {
	router := setupAuthHandlers(t)
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	require.NotEqual(t, "", cookie, "login set no cookie")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/account/me", nil).WithContext(ctx)
	req.Header.Set("Cookie", cookie)
	rec := httptest.NewRecorder()
	panicked := false
	func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		router.ServeHTTP(rec, req)
	}()
	assert.True(t, panicked, "me on cancelled context must panic into recovery (status %d body %s)", rec.Code, rec.Body.String())
}

func TestGoogleFlowCookieOnHTTPSOrigin(t *testing.T) {
	router, _ := setupAuthHandlersFull(t, "https://ekartoteka.example.com", &fakeGoogleClient{})
	rec := doAuth(t, router, http.MethodGet, "/api/auth/google?callbackUrl=/dashboard", "", "")
	require.Equal(t, http.StatusFound, rec.Code, "start: %d %s", rec.Code, rec.Body.String())
	cookie := rec.Header().Get("Set-Cookie")
	assert.True(t, strings.Contains(cookie, "__Host-ekartoteka_google="), "https flow cookie = %q, want the __Host- secure cookie", cookie)
	assert.True(t, strings.Contains(cookie, "Secure"), "https flow cookie = %q, want the __Host- secure cookie", cookie)
}

func TestSessionRefreshEndsDeletedAccount(t *testing.T) {
	router, db := setupAuthHandlersFull(t, "http://localhost:3000")
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	require.Equal(t, http.StatusOK, login.Code, "login: %d %s", login.Code, login.Body.String())
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	_, err := db.Writer().Exec(context.Background(), `DELETE FROM "User" WHERE id = 'user-1'`)
	require.NoError(t, err)
	rec := doAuth(t, router, http.MethodPost, "/api/auth/session", cookie, "")
	require.Equal(t, 200, rec.Code, "refresh after deletion: %d %s, want the null session", rec.Code, rec.Body.String())
	require.Equal(t, "null", rec.Body.String(), "refresh after deletion: %d %s, want the null session", rec.Code, rec.Body.String())
}

func TestAuthFormsRejectMalformedJSON(t *testing.T) {
	router := setupAuthHandlers(t)
	cases := []struct{ path, body string }{
		{"/api/auth/register", `{`},
		{"/api/auth/password/forgot", `{`},
		{"/api/auth/password/reset", `{`},
		{"/api/auth/email/verify", `{`},
	}
	for _, tc := range cases {
		rec := doAuth(t, router, http.MethodPost, tc.path, "", tc.body)
		assert.Equal(t, http.StatusBadRequest, rec.Code, "%s: %d %s, want 400", tc.path, rec.Code, rec.Body.String())
	}
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	rec := doAuth(t, router, http.MethodPatch, "/api/account/profile", cookie, `{`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "profile: %d %s, want 400", rec.Code, rec.Body.String())
}
