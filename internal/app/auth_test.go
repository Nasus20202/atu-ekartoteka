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

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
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
	if err != nil {
		t.Fatal(err)
	}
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
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	c.status, c.body = res.StatusCode, string(raw)
	return c
}

func (c *client) expect(status int, body string) {
	c.t.Helper()
	if c.status != status || (body != "" && !httpxtest.JSONEqual(c.body, body)) {
		c.t.Errorf("got %d %s, want %d %s", c.status, c.body, status, body)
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
	if c.status != http.StatusOK || c.field("email") != "boss@example.com" || c.field("role") != "ADMIN" {
		t.Fatalf("me = %d %s", c.status, c.body)
	}
	c.do(http.MethodGet, "/api/auth/session", "")
	if user, _ := c.field("user").(map[string]any); user == nil || user["mustChangePassword"] != false || c.field("expires") == nil {
		t.Errorf("session = %s", c.body)
	}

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
	if err != nil {
		t.Fatal(err)
	}

	c.do(http.MethodPost, "/api/auth/login", `{"email":"forced@example.com","password":"Temporary1!"}`)
	if user, _ := c.field("user").(map[string]any); c.status != http.StatusOK || user["mustChangePassword"] != true {
		t.Fatalf("login = %d %s", c.status, c.body)
	}
	c.do(http.MethodPost, "/api/account/verification", "").
		expect(http.StatusForbidden, `{"code":"password-change-required","message":"Password change required"}`)
	c.do(http.MethodGet, "/api/account/me", "").expect(http.StatusOK, "")

	c.do(http.MethodPatch, "/api/account/profile", `{"newPassword":"NewPassword1!"}`)
	if c.status != http.StatusOK || c.field("mustChangePassword") != false {
		t.Fatalf("profile = %d %s", c.status, c.body)
	}
	// The token still says so until the session is refreshed from the database.
	c.do(http.MethodGet, "/api/auth/session", "")
	if user, _ := c.field("user").(map[string]any); user["mustChangePassword"] != true {
		t.Errorf("session before refresh = %s", c.body)
	}
	c.do(http.MethodPost, "/api/auth/session", "")
	if user, _ := c.field("user").(map[string]any); user["mustChangePassword"] != false {
		t.Fatalf("session after refresh = %s", c.body)
	}
	c.do(http.MethodPost, "/api/account/verification", "").expect(http.StatusOK, "")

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
		if err != nil {
			t.Fatal(err)
		}
		_ = res.Body.Close()
		return res.StatusCode
	}
	if status := send("https://evil.example"); status != http.StatusForbidden {
		t.Errorf("foreign origin = %d", status)
	}
	// AUTH_URL is the public origin, also when a proxy changes the Host.
	if status := send("http://localhost"); status != http.StatusNoContent {
		t.Errorf("public origin = %d", status)
	}
}
