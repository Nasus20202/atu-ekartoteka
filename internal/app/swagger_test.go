package app

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

const testPassword = "Password123!"

func newSwaggerServer(t *testing.T) (string, *cookiejar.Jar) {
	t.Helper()
	logtest.Start(t)
	t.Setenv("SMTP_HOST", "")
	db := dbtest.New(t)
	cfg := configOf(map[string]string{
		"DATABASE_URL": db.URL, "WEB_DIR": t.TempDir(),
		"AUTH_SECRET": testAuthSecret, "AUTH_URL": "http://localhost",
		"ENABLE_SWAGGER": "true",
	})
	parts, err := buildParts(cfg, db.DB, newShared())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewRouter(cfg, db.DB, parts, Telemetry{}))
	t.Cleanup(server.Close)
	jar, _ := cookiejar.New(nil)
	return server.URL, jar
}

func swaggerDo(t *testing.T, base string, jar *cookiejar.Jar, follow bool, method, path, body string) (int, string, string) {
	t.Helper()
	client := &http.Client{Jar: jar}
	if !follow {
		client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	}
	req, _ := http.NewRequestWithContext(context.Background(), method, base+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header.Get("Location"), string(raw)
}

func TestSwaggerAccessThroughTheServer(t *testing.T) {
	base, jar := newSwaggerServer(t)

	// Anonymous browser request goes to sign-in and back to the UI itself.
	status, location, _ := swaggerDo(t, base, jar, false, http.MethodGet, "/swagger", "")
	if status != http.StatusTemporaryRedirect || !strings.Contains(location, "callbackUrl=%2Fswagger%2Findex.html") {
		t.Fatalf("anonymous /swagger = %d %q", status, location)
	}
	status, location, _ = swaggerDo(t, base, jar, false, http.MethodGet, "/swagger/", "")
	if status != http.StatusTemporaryRedirect || !strings.Contains(location, "callbackUrl=") || !strings.Contains(location, "swagger") {
		t.Fatalf("anonymous /swagger/ = %d %q", status, location)
	}

	// The first registered account is an administrator.
	status, _, body := swaggerDo(t, base, jar, true, http.MethodPost, "/api/auth/register",
		`{"email":"boss@example.com","password":"`+testPassword+`","isFirstAdmin":true,"turnstileToken":null}`)
	if status != http.StatusOK || !strings.Contains(body, `"ok":true`) {
		t.Fatalf("register admin = %d %s", status, body)
	}
	status, _, body = swaggerDo(t, base, jar, true, http.MethodGet, "/swagger/", "")
	if status != http.StatusOK || !strings.Contains(body, "swagger") {
		t.Fatalf("admin UI = %d %q", status, body[:min(120, len(body))])
	}
	status, _, body = swaggerDo(t, base, jar, true, http.MethodGet, "/swagger/doc.json", "")
	if status != http.StatusOK || !strings.Contains(body, `"openapi"`) || !strings.Contains(body, `"/api/health"`) {
		t.Fatalf("admin spec = %d %q", status, body[:min(200, len(body))])
	}

	// A tenant is refused.
	tenantJar, _ := cookiejar.New(nil)
	status, _, body = swaggerDo(t, base, tenantJar, true, http.MethodPost, "/api/auth/register",
		`{"email":"tenant@example.com","password":"`+testPassword+`","turnstileToken":null}`)
	if status != http.StatusOK {
		t.Fatalf("register tenant = %d %s", status, body)
	}
	status, _, _ = swaggerDo(t, base, tenantJar, false, http.MethodGet, "/swagger/doc.json", "")
	if status != http.StatusForbidden {
		t.Fatalf("tenant spec status = %d, want 403", status)
	}
}
