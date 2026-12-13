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
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if _, err := db.Writer().Exec(context.Background(),
		`INSERT INTO public."User" (id, email, password, name, role, status, "createdAt", "updatedAt", "emailVerified", "authMethod", "mustChangePassword")
		 VALUES ('user-1', 'tenant@handlers.test', $1, 'Jan Kowalski', 'TENANT', 'APPROVED', $2, $2, true, 'CREDENTIALS', false)`,
		hash, now); err != nil {
		t.Fatal(err)
	}
	sessions, err := session.New(session.Config{
		Secret:    "test-secret-for-handlers-32-bytes!!",
		PublicURL: publicURL,
	})
	if err != nil {
		t.Fatal(err)
	}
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

	if rec := doAuth(t, router, http.MethodGet, "/api/auth/session", "", ""); rec.Code != 200 || rec.Body.String() != "null" {
		t.Fatalf("anonymous session: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"WrongPassword1!"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong password: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"ghost@handlers.test","password":"AdminPassword123!"}`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown user: %d", rec.Code)
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{`); rec.Code != http.StatusUnauthorized {
		t.Fatalf("malformed login: %d", rec.Code)
	}

	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	if cookie == "" {
		t.Fatal("login set no cookie")
	}

	if rec := doAuth(t, router, http.MethodGet, "/api/auth/session", cookie, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"user":{"id":"user-1"`) {
		t.Fatalf("session read: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/session", cookie, ""); rec.Code != http.StatusOK {
		t.Fatalf("session refresh: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/account/me", cookie, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), "tenant@handlers.test") {
		t.Fatalf("me: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/account/me", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous me: %d", rec.Code)
	}
	if rec := doAuth(t, router, http.MethodPatch, "/api/account/profile", cookie, `{"name":"Janusz Kowalski"}`); rec.Code != http.StatusOK {
		t.Fatalf("profile patch: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/account/verification", cookie, ""); rec.Code >= 500 {
		t.Fatalf("verification resend for verified user: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/logout", cookie, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("logout: %d", rec.Code)
	}
}

func TestAuthPublicForms(t *testing.T) {
	router := setupAuthHandlers(t)

	register := doAuth(t, router, http.MethodPost, "/api/auth/register", "", `{"email":"new@handlers.test","password":"AdminPassword123!","name":"Nowy Użytkownik"}`)
	if register.Code != 200 || !strings.Contains(register.Body.String(), `"ok":true`) {
		t.Fatalf("register: %d %s", register.Code, register.Body.String())
	}
	duplicate := doAuth(t, router, http.MethodPost, "/api/auth/register", "", `{"email":"new@handlers.test","password":"AdminPassword123!","name":"Nowy"}`)
	if duplicate.Code != 200 || !strings.Contains(duplicate.Body.String(), `"ok":false`) {
		t.Fatalf("duplicate register: %d %s", duplicate.Code, duplicate.Body.String())
	}
	forgot := doAuth(t, router, http.MethodPost, "/api/auth/password/forgot", "", `{"email":"tenant@handlers.test"}`)
	if forgot.Code != 200 || !strings.Contains(forgot.Body.String(), `"ok":true`) {
		t.Fatalf("forgot: %d %s", forgot.Code, forgot.Body.String())
	}
	ghost := doAuth(t, router, http.MethodPost, "/api/auth/password/forgot", "", `{"email":"ghost@handlers.test"}`)
	if ghost.Code != 200 || !strings.Contains(ghost.Body.String(), `"ok":true`) {
		t.Fatalf("forgot unknown must look identical: %d %s", ghost.Code, ghost.Body.String())
	}
	reset := doAuth(t, router, http.MethodPost, "/api/auth/password/reset", "", `{"token":"bogus","password":"AdminPassword123!"}`)
	if reset.Code != 200 || !strings.Contains(reset.Body.String(), `"ok":false`) {
		t.Fatalf("reset bogus token: %d %s", reset.Code, reset.Body.String())
	}
	verify := doAuth(t, router, http.MethodPost, "/api/auth/email/verify", "", `{"token":"bogus"}`)
	if verify.Code != 200 || !strings.Contains(verify.Body.String(), `"ok":false`) {
		t.Fatalf("verify bogus token: %d %s", verify.Code, verify.Body.String())
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/auth/google", "", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("google disabled: %d", rec.Code)
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/auth/callback/google?code=x&state=y", "", ""); rec.Code >= 500 {
		t.Fatalf("google callback without flow: %d", rec.Code)
	}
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
	if start.Code != http.StatusFound || !strings.Contains(start.Header().Get("Location"), "accounts.google.com/authorize") {
		t.Fatalf("start: %d %q", start.Code, start.Header().Get("Location"))
	}
	flowCookie := strings.SplitN(start.Header().Get("Set-Cookie"), ";", 2)[0]
	if flowCookie == "" {
		t.Fatal("start set no flow cookie")
	}
	finish := func(path string) *httptest.ResponseRecorder {
		return doAuth(t, router, http.MethodGet, path, flowCookie, "")
	}
	if rec := finish("/api/auth/callback/google?code=code-1&state=wrong"); rec.Code != http.StatusFound || rec.Header().Get("Location") != failed {
		t.Errorf("state mismatch: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	if rec := finish("/api/auth/callback/google?error=access_denied&state=" + fake.state); rec.Code != http.StatusFound || rec.Header().Get("Location") != failed {
		t.Errorf("google error param: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	ok := finish("/api/auth/callback/google?code=code-1&state=" + fake.state)
	if ok.Code != http.StatusFound || ok.Header().Get("Location") != "/votings" {
		t.Errorf("finish success: %d %q", ok.Code, ok.Header().Get("Location"))
	}
	if ok.Header().Get("Set-Cookie") == "" {
		t.Error("finish success must set the session cookie")
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/auth/callback/google?code=x&state=y", "", ""); rec.Code != http.StatusFound || rec.Header().Get("Location") != failed {
		t.Errorf("no flow cookie: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestGoogleHandlersErrors(t *testing.T) {
	fake := &fakeGoogleClient{urlErr: errBoom}
	router := setupAuthHandlers(t, fake)
	if rec := doAuth(t, router, http.MethodGet, "/api/auth/google", "", ""); rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login?error=AccessDenied" {
		t.Errorf("start error: %d %q", rec.Code, rec.Header().Get("Location"))
	}

	yes := true
	fake2 := &fakeGoogleClient{identity: auth.GoogleIdentity{Email: "tenant@handlers.test", EmailVerified: &yes}, exchangeErr: errBoom}
	router2 := setupAuthHandlers(t, fake2)
	start := doAuth(t, router2, http.MethodGet, "/api/auth/google", "", "")
	flowCookie := strings.SplitN(start.Header().Get("Set-Cookie"), ";", 2)[0]
	rec := doAuth(t, router2, http.MethodGet, "/api/auth/callback/google?code=x&state="+fake2.state, flowCookie, "")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "/login?error=AccessDenied" {
		t.Errorf("exchange error: %d %q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestSessionRefreshFailurePaths(t *testing.T) {
	router := setupAuthHandlers(t)

	// Anonymous refresh answers the null session, like the read.
	if rec := doAuth(t, router, http.MethodPost, "/api/auth/session", "", ""); rec.Code != 200 || rec.Body.String() != "null" {
		t.Fatalf("anonymous refresh: %d %s", rec.Code, rec.Body.String())
	}

	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	if cookie == "" {
		t.Fatal("login set no cookie")
	}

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
	if rec := cancelled(http.MethodPost, "/api/auth/session", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("refresh on cancelled context: %d %s, want 500", rec.Code, rec.Body.String())
	}
	// Sign-in fails the same way instead of leaking a refusal.
	if rec := cancelled(http.MethodPost, "/api/auth/login", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`); rec.Code != http.StatusInternalServerError {
		t.Errorf("login on cancelled context: %d %s, want 500", rec.Code, rec.Body.String())
	}
}

func TestMeAfterDeletionAndOnStoreFailure(t *testing.T) {
	router, db := setupAuthHandlersFull(t, "http://localhost:3000")
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]

	if _, err := db.Writer().Exec(context.Background(), `DELETE FROM "User" WHERE id = 'user-1'`); err != nil {
		t.Fatal(err)
	}
	if rec := doAuth(t, router, http.MethodGet, "/api/account/me", cookie, ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me after deletion: %d %s, want 401", rec.Code, rec.Body.String())
	}
}

func TestMePanicsOnStoreFailure(t *testing.T) {
	router := setupAuthHandlers(t)
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	if cookie == "" {
		t.Fatal("login set no cookie")
	}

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
	if !panicked {
		t.Errorf("me on cancelled context must panic into recovery (status %d body %s)", rec.Code, rec.Body.String())
	}
}

func TestGoogleFlowCookieOnHTTPSOrigin(t *testing.T) {
	router, _ := setupAuthHandlersFull(t, "https://ekartoteka.example.com", &fakeGoogleClient{})
	rec := doAuth(t, router, http.MethodGet, "/api/auth/google?callbackUrl=/dashboard", "", "")
	if rec.Code != http.StatusFound {
		t.Fatalf("start: %d %s", rec.Code, rec.Body.String())
	}
	cookie := rec.Header().Get("Set-Cookie")
	if !strings.Contains(cookie, "__Host-ekartoteka_google=") || !strings.Contains(cookie, "Secure") {
		t.Errorf("https flow cookie = %q, want the __Host- secure cookie", cookie)
	}
}

func TestSessionRefreshEndsDeletedAccount(t *testing.T) {
	router, db := setupAuthHandlersFull(t, "http://localhost:3000")
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	if login.Code != http.StatusOK {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	if _, err := db.Writer().Exec(context.Background(), `DELETE FROM "User" WHERE id = 'user-1'`); err != nil {
		t.Fatal(err)
	}
	rec := doAuth(t, router, http.MethodPost, "/api/auth/session", cookie, "")
	if rec.Code != 200 || rec.Body.String() != "null" {
		t.Fatalf("refresh after deletion: %d %s, want the null session", rec.Code, rec.Body.String())
	}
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
		if rec := doAuth(t, router, http.MethodPost, tc.path, "", tc.body); rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s, want 400", tc.path, rec.Code, rec.Body.String())
		}
	}
	login := doAuth(t, router, http.MethodPost, "/api/auth/login", "", `{"email":"tenant@handlers.test","password":"AdminPassword123!"}`)
	cookie := strings.SplitN(login.Header().Get("Set-Cookie"), ";", 2)[0]
	if rec := doAuth(t, router, http.MethodPatch, "/api/account/profile", cookie, `{`); rec.Code != http.StatusBadRequest {
		t.Errorf("profile: %d %s, want 400", rec.Code, rec.Body.String())
	}
}
