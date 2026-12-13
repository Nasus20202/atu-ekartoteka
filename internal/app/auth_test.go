package app

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"

	"github.com/stretchr/testify/assert"
)

type client struct {
	t      *testing.T
	base   string
	http   *http.Client
	status int
	body   string
}

func newAuthServer(t *testing.T) (*client, *dbtest.Database) {
	t.Helper()
	logtest.Start(t)
	t.Setenv("SMTP_HOST", "")
	db := dbtest.New(t)
	cfg := configOf(map[string]string{
		"DATABASE_URL": db.URL, "WEB_DIR": t.TempDir(),
		"AUTH_SECRET": testAuthSecret, "AUTH_URL": "http://localhost",
	})
	parts, err := buildParts(cfg, db.DB, newShared())
	require.NoError(t, err)
	server := httptest.NewServer(NewRouter(cfg, db.DB, parts, Telemetry{}))
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: server.URL, http: &http.Client{Jar: jar}}, db
}

func (c *client) do(method, path, body string) *client {
	c.t.Helper()
	req, _ := http.NewRequestWithContext(context.Background(), method, c.base+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	require.NoError(c.t, err)
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	c.status, c.body = res.StatusCode, string(raw)
	return c
}

func (c *client) expect(status int, body string) {
	c.t.Helper()
	assert.Equal(c.t, status, c.status, "got %d %s, want %d %s", c.status, c.body, status, body)
	if body != "" {
		assert.JSONEq(c.t, body, c.body)
	}
}

func (c *client) field(name string) any {
	var parsed map[string]any
	_ = json.Unmarshal([]byte(c.body), &parsed)
	return parsed[name]
}

func TestAuthFlowThroughTheServer(t *testing.T) {
	c, _ := newAuthServer(t)
	const password = "Password123!"

	c.do(http.MethodGet, "/api/auth/session", "").expect(http.StatusOK, "null")
	c.do(http.MethodGet, "/api/account/me", "").expect(http.StatusUnauthorized, `{"code":"unauthenticated","message":"You must be signed in"}`)

	// Registration signs the new account in with the same answer.
	c.do(http.MethodPost, "/api/auth/register", `{"email":"Boss@Example.com","password":"`+password+`","isFirstAdmin":true,"turnstileToken":null}`).
		expect(http.StatusOK, `{"ok":true,"data":{"requiresVerification":false}}`)
	c.do(http.MethodGet, "/api/account/me", "")
	require.Equal(t, http.StatusOK, c.status, "me = %d %s", c.status, c.body)
	require.Equal(t, "boss@example.com", c.field("email"), "me = %d %s", c.status, c.body)
	require.Equal(t, "ADMIN", c.field("role"), "me = %d %s", c.status, c.body)
	c.do(http.MethodGet, "/api/auth/session", "")
	user, _ := c.field("user").(map[string]any)
	assert.NotNil(t, user, "session = %s", c.body)
	assert.Equal(t, false, user["mustChangePassword"], "session = %s", c.body)
	assert.NotNil(t, c.field("expires"), "session = %s", c.body)

	c.do(http.MethodPost, "/api/auth/logout", "").expect(http.StatusNoContent, "")
	c.do(http.MethodGet, "/api/account/me", "").expect(http.StatusUnauthorized, "")

	wrong := `{"code":"invalid-credentials","message":"Invalid email or password"}`
	c.do(http.MethodPost, "/api/auth/login", `{"email":"boss@example.com","password":"nope"}`).expect(http.StatusUnauthorized, wrong)
	c.do(http.MethodPost, "/api/auth/login", `{"email":"who@example.com","password":"`+password+`"}`).expect(http.StatusUnauthorized, wrong)
	c.do(http.MethodPost, "/api/auth/login", `not json`).expect(http.StatusUnauthorized, wrong)
	c.do(http.MethodPost, "/api/auth/login", `{"email":"boss@example.com","password":"`+password+`"}`).expect(http.StatusOK, "")
	c.do(http.MethodGet, "/api/account/me", "").expect(http.StatusOK, "")

	// The public forms answer the whole result object with 200.
	c.do(http.MethodPost, "/api/auth/register", `null`).expect(http.StatusOK, `{"ok":false,"error":"Email and password are required","code":"invalid"}`)
	c.do(http.MethodPost, "/api/auth/register", `{"email":"x@example.com","password":"`+password+`","isFirstAdmin":true}`).
		expect(http.StatusOK, `{"ok":false,"error":"An administrator already exists in the system","code":"invalid"}`)
	c.do(http.MethodPost, "/api/auth/email/verify", `{"token":"nope"}`).expect(http.StatusOK, `{"ok":false,"error":"Invalid verification token","code":"invalid"}`)
	c.do(http.MethodPost, "/api/auth/password/forgot", `{"email":"nobody@example.com"}`).expect(http.StatusOK, `{"ok":true}`)
	c.do(http.MethodPost, "/api/auth/password/reset", `{"token":"nope","password":"`+password+`"}`).
		expect(http.StatusOK, `{"ok":false,"error":"Invalid or expired token","code":"invalid"}`)
	c.do(http.MethodPost, "/api/account/verification", "").expect(http.StatusBadRequest, `{"code":"invalid","message":"Email is already verified"}`)
}

func TestForcedPasswordChangeThroughTheServer(t *testing.T) {
	c, db := newAuthServer(t)
	hash, _ := auth.HashPassword("Temporary1!")
	_, err := db.DB.Writer().Exec(context.Background(),
		`INSERT INTO "User" (id, email, password, "mustChangePassword", "updatedAt") VALUES ('u1', 'forced@example.com', $1, true, now())`, hash)
	require.NoError(t, err)

	c.do(http.MethodPost, "/api/auth/login", `{"email":"forced@example.com","password":"Temporary1!"}`)
	user, _ := c.field("user").(map[string]any)
	require.Equal(t, http.StatusOK, c.status, "login = %d %s", c.status, c.body)
	require.Equal(t, true, user["mustChangePassword"], "login = %d %s", c.status, c.body)
	c.do(http.MethodPost, "/api/account/verification", "").
		expect(http.StatusForbidden, `{"code":"password-change-required","message":"Password change required"}`)
	c.do(http.MethodGet, "/api/account/me", "").expect(http.StatusOK, "")

	c.do(http.MethodPatch, "/api/account/profile", `{"newPassword":"NewPassword1!"}`)
	require.Equal(t, http.StatusOK, c.status, "profile = %d %s", c.status, c.body)
	require.Equal(t, false, c.field("mustChangePassword"), "profile = %d %s", c.status, c.body)
	// The same session is let through at once: the flag is read from the database.
	c.do(http.MethodGet, "/api/auth/session", "")
	user, _ = c.field("user").(map[string]any)
	require.Equal(t, false, user["mustChangePassword"], "session after the change = %s", c.body)
	c.do(http.MethodPost, "/api/account/verification", "").expect(http.StatusOK, "")

	// A change forced on an account already signed in holds the session back
	// on its next request.
	_, err = db.DB.Writer().Exec(context.Background(), `UPDATE "User" SET "mustChangePassword" = true WHERE id = 'u1'`)
	require.NoError(t, err)
	c.do(http.MethodPost, "/api/account/verification", "").
		expect(http.StatusForbidden, `{"code":"password-change-required","message":"Password change required"}`)
	c.do(http.MethodGet, "/api/auth/session", "")
	user, _ = c.field("user").(map[string]any)
	require.Equal(t, true, user["mustChangePassword"], "session after a forced change = %s", c.body)

	// A deleted account loses its session on the next refresh.
	_, _ = db.DB.Writer().Exec(context.Background(), `DELETE FROM "User" WHERE id = 'u1'`)
	c.do(http.MethodPost, "/api/auth/session", "").expect(http.StatusOK, "null")
	c.do(http.MethodGet, "/api/auth/session", "").expect(http.StatusOK, "null")
}

func TestCrossOriginRequestsAreRefused(t *testing.T) {
	c, _ := newAuthServer(t)
	send := func(origin string) int {
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, c.base+"/api/auth/logout", nil)
		req.Header.Set("Sec-Fetch-Site", "cross-site")
		req.Header.Set("Origin", origin)
		res, err := c.http.Do(req)
		require.NoError(t, err)
		_ = res.Body.Close()
		return res.StatusCode
	}
	status := send("https://evil.example")
	assert.Equal(t, http.StatusForbidden, status, "foreign origin = %d", status)
	// AUTH_URL is the public origin, also when a proxy changes the Host.
	status = send("http://localhost")
	assert.Equal(t, http.StatusNoContent, status, "public origin = %d", status)
}
