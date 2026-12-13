package app

import (
	"context"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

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
	})
	parts, err := buildParts(cfg, db.DB, newShared())
	require.NoError(t, err)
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
	require.NoError(t, err)
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header.Get("Location"), string(raw)
}

func TestSwaggerAccessThroughTheServer(t *testing.T) {
	base, jar := newSwaggerServer(t)

	// Anonymous browser request goes to sign-in and back to the UI itself.
	status, location, _ := swaggerDo(t, base, jar, false, http.MethodGet, "/swagger", "")
	require.Equal(t, http.StatusTemporaryRedirect, status, "anonymous /swagger = %d %q", status, location)
	require.True(t, strings.Contains(location, "callbackUrl=%2Fswagger%2Findex.html"), "anonymous /swagger = %d %q", status, location)
	status, location, _ = swaggerDo(t, base, jar, false, http.MethodGet, "/swagger/", "")
	require.Equal(t, http.StatusTemporaryRedirect, status, "anonymous /swagger/ = %d %q", status, location)
	require.True(t, strings.Contains(location, "callbackUrl="), "anonymous /swagger/ = %d %q", status, location)
	require.True(t, strings.Contains(location, "swagger"), "anonymous /swagger/ = %d %q", status, location)

	// The first registered account is an administrator.
	status, _, body := swaggerDo(t, base, jar, true, http.MethodPost, "/api/auth/register",
		`{"email":"boss@example.com","password":"`+testPassword+`","isFirstAdmin":true,"turnstileToken":null}`)
	require.Equal(t, http.StatusOK, status, "register admin = %d %s", status, body)
	require.True(t, strings.Contains(body, `"ok":true`), "register admin = %d %s", status, body)
	status, _, body = swaggerDo(t, base, jar, true, http.MethodGet, "/swagger/", "")
	require.Equal(t, http.StatusOK, status, "admin UI = %d %q", status, body[:min(120, len(body))])
	require.True(t, strings.Contains(body, "swagger"), "admin UI = %d %q", status, body[:min(120, len(body))])
	status, _, body = swaggerDo(t, base, jar, true, http.MethodGet, "/swagger/doc.json", "")
	require.Equal(t, http.StatusOK, status, "admin spec = %d %q", status, body[:min(200, len(body))])
	require.True(t, strings.Contains(body, `"openapi"`), "admin spec = %d %q", status, body[:min(200, len(body))])
	require.True(t, strings.Contains(body, `"/api/health"`), "admin spec = %d %q", status, body[:min(200, len(body))])

	// A tenant is refused.
	tenantJar, _ := cookiejar.New(nil)
	status, _, body = swaggerDo(t, base, tenantJar, true, http.MethodPost, "/api/auth/register",
		`{"email":"tenant@example.com","password":"`+testPassword+`","turnstileToken":null}`)
	require.Equal(t, http.StatusOK, status, "register tenant = %d %s", status, body)
	status, _, _ = swaggerDo(t, base, tenantJar, false, http.MethodGet, "/swagger/doc.json", "")
	require.Equal(t, http.StatusForbidden, status, "tenant spec status = %d, want 403", status)
}
