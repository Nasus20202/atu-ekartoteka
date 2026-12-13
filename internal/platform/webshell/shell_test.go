package webshell_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"

	"github.com/stretchr/testify/require"
)

const (
	apartmentID = "apt-1"
	indexHTML   = `<!doctype html><html lang="pl"><head><meta charset="utf-8"/>` +
		"<!--app-head:start-->\n<title>ATU Ekartoteka</title>\n<!--app-head:end-->" +
		`<script type="module" src="/assets/index-abc.js"></script></head><body><div id="root"></div></body></html>`
)

// Users of the fake stores, named by the X-Test-User header.
var accounts = map[string]webshell.Account{
	"admin":   {Role: "ADMIN", Status: "APPROVED"},
	"tenant":  {Role: "TENANT", Status: "APPROVED"},
	"empty":   {Role: "TENANT", Status: "APPROVED"},
	"pending": {Role: "TENANT", Status: "PENDING"},
	"exadmin": {Role: "ADMIN", Status: "REJECTED"},
	"must":    {Role: "TENANT", Status: "APPROVED", MustChangePassword: true},
}

type fakeStores struct{}

func (fakeStores) Authenticate(r *http.Request) (httpx.Identity, bool) {
	user := r.Header.Get("X-Test-User")
	return httpx.Identity{UserID: user}, user != ""
}

func (fakeStores) HasAdminAccess(_ context.Context, userID string) (bool, error) {
	account := accounts[userID]
	return account.Role == "ADMIN" && account.Status == "APPROVED", nil
}

func (fakeStores) FindAccount(_ context.Context, userID string) (webshell.Account, bool, error) {
	account, found := accounts[userID]
	return account, found, nil
}

func (fakeStores) DefaultApartmentID(_ context.Context, userID string) (string, bool, error) {
	return apartmentID, userID == "tenant" || userID == "must", nil
}

func newServer(t *testing.T, security webshell.SecurityConfig) http.Handler {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"index.html":           indexHTML,
		"assets/index-abc.js":  "console.log(1)",
		"fonts/Geist-Bold.ttf": "font",
		"logo.png":             "png",
		".secret":              "hidden",
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		err := os.MkdirAll(filepath.Dir(path), 0o750)
		require.NoError(t, err)
		err = os.WriteFile(path, []byte(content), 0o600)
		require.NoError(t, err)
	}

	stores := fakeStores{}
	router := httpx.NewRouter(stores, stores, logging.New("test"))
	shell := webshell.New(webshell.Config{WebDir: dir, Security: security}, stores, stores, logging.New("webshell"))
	webshell.Register(router, shell)
	router.Get(httpx.Public, "/api/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]string{"status": "healthy"})
	})
	done := func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]bool{"ok": true})
	}
	router.Post(httpx.Public, "/register", done)
	router.Patch(httpx.User, "/api/account/profile", done)
	router.Get(httpx.User, "/api/dashboard/summary", done)
	router.Get(httpx.Admin, "/api/admin/users", done)
	return router
}

func request(handler http.Handler, method, target, user string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://localhost"+target, nil)
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

// Each row is a request, the account it is sent as, and the status and the
// redirect target the page answers with.
func TestPageRequests(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	cases := []struct {
		user, target string
		status       int
		location     string
	}{
		// Anonymous: the proxy sends protected pages to the login.
		{"", "/", 307, "/login"},
		{"", "/login", 200, ""},
		{"", "/change-password", 200, ""},
		{"", "/dashboard", 307, "/login?callbackUrl=%2Fdashboard"},
		{"", "/dashboard/profile?from=e2e", 307, "/login?callbackUrl=%2Fdashboard%2Fprofile%3Ffrom%3De2e"},
		{"", "/admin/users?x=1&y=2", 307, "/login?callbackUrl=%2Fadmin%2Fusers%3Fx%3D1%26y%3D2"},
		{"", "/dashboard/nope", 307, "/login?callbackUrl=%2Fdashboard%2Fnope"},
		{"", "/dashboard/x?", 307, "/login?callbackUrl=%2Fdashboard%2Fx"},
		{"", "/nope", 404, ""},
		{"", "/logout", 404, ""},
		{"", "/api/nope", 404, ""},
		{"", "/LOGIN", 404, ""},
		// Trailing and repeated slashes.
		{"", "/login/", 308, "/login"},
		{"", "/dashboard/?a=1", 308, "/dashboard?a=1"},
		{"", "//login", 308, "/login"},
		{"must", "/nope/", 308, "/nope"},
		// Approved tenant.
		{"tenant", "/", 307, "/dashboard"},
		{"tenant", "/change-password", 307, "/dashboard"},
		{"tenant", "/change-password?x=1&y=a%20b", 307, "/dashboard"},
		{"tenant", "/dashboard", 200, ""},
		{"tenant", "/dashboard/charges", 200, ""},
		{"tenant", "/dashboard/settlements", 307, "/dashboard/settlements/" + apartmentID},
		{"tenant", "/dashboard/settlements?x=1", 307, "/dashboard/settlements/" + apartmentID},
		{"tenant", "/dashboard/settlements/" + apartmentID, 200, ""},
		{"tenant", "/admin", 307, "/dashboard"},
		{"pending", "/admin", 307, "/dashboard"},
		{"exadmin", "/admin", 307, "/dashboard"},
		{"", "/admin", 307, "/login?callbackUrl=%2Fadmin"},
		{"tenant", "/admin/apartments", 307, "/dashboard"},
		{"tenant", "/admin/users", 307, "/dashboard"},
		{"tenant", "/admin/import", 307, "/dashboard"},
		{"tenant", "/admin/votings/v1/edit", 307, "/dashboard"},
		{"tenant", "/admin/nope", 404, ""},
		{"tenant", "/dashboard/nope", 404, ""},
		// An approved tenant without apartments sees the empty settlements page.
		{"empty", "/dashboard/settlements", 200, ""},
		// Admin.
		{"admin", "/", 307, "/admin/apartments"},
		{"exadmin", "/", 307, "/admin/apartments"},
		{"deleted", "/", 307, "/dashboard"},
		{"admin", "/admin", 307, "/admin/apartments"},
		{"admin", "/admin/apartments", 200, ""},
		{"admin", "/admin/votings/v1/edit", 200, ""},
		{"admin", "/dashboard/settlements", 200, ""},
		{"admin", "/change-password", 307, "/dashboard"},
		// Accounts that lost access.
		{"pending", "/dashboard/settlements", 307, "/dashboard"},
		{"pending", "/dashboard/charges", 307, "/dashboard"},
		{"pending", "/dashboard/settlements/x", 307, "/dashboard"},
		{"deleted", "/dashboard/votings/v1", 307, "/dashboard"},
		{"pending", "/dashboard", 200, ""},
		{"pending", "/dashboard/profile", 200, ""},
		{"pending", "/admin/users", 307, "/dashboard"},
		{"exadmin", "/admin/users", 307, "/dashboard"},
		{"deleted", "/dashboard/settlements", 307, "/dashboard"},
		{"deleted", "/dashboard/profile", 200, ""},
		{"deleted", "/admin/settings", 307, "/dashboard"},
		{"deleted", "/admin", 307, "/dashboard"},
		// Forced password change: everything outside the allowlist.
		{"must", "/", 307, "/change-password"},
		{"must", "/login", 200, ""},
		{"must", "/privacy", 200, ""},
		{"must", "/change-password", 200, ""},
		{"must", "/register", 307, "/change-password"},
		{"must", "/dashboard", 307, "/change-password"},
		{"must", "/dashboard/settlements?x=1", 307, "/change-password"},
		{"must", "/admin/users", 307, "/change-password"},
		{"must", "/nope", 307, "/change-password"},
		{"must", "/api/health", 200, ""},
		{"must", "/api/nope", 403, ""},
		{"must", "/logout", 307, "/change-password"},
		{"must", "/logo.png", 200, ""}, // a real static file
		{"must", "/dashboard/x.png", 307, "/change-password"},
		{"", "/dashboard/x.png", 307, "/login?callbackUrl=%2Fdashboard%2Fx.png"},
		{"", "/admin/a.svg/b", 307, "/login?callbackUrl=%2Fadmin%2Fa.svg%2Fb"},
		{"tenant", "/dashboard/x.png", 404, ""},
		{"", "/nope.svg", 404, ""},
		{"must", "/favicon.ico", 200, ""},
	}
	for _, c := range cases {
		response := request(server, http.MethodGet, c.target, c.user)
		assert.Equal(t, c.status, response.Code, "%q GET %s: %d %q, want %d %q", c.user, c.target, response.Code, response.Header().Get("Location"), c.status, c.location)
		assert.Equal(t, c.location, response.Header().Get("Location"), "%q GET %s: %d %q, want %d %q", c.user, c.target, response.Code, response.Header().Get("Location"), c.status, c.location)
		assert.True(t, c.location == "" || strings.Contains(response.Body.String(), `href="`+c.location+`"`), "%q GET %s: redirect body %q", c.user, c.target, response.Body.String())
	}
}

func TestOtherMethods(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	cases := []struct {
		method, user, target string
		status               int
		location             string
	}{
		{http.MethodHead, "", "/dashboard", 307, "/login?callbackUrl=%2Fdashboard"},
		{http.MethodHead, "", "/login", 200, ""},
		{http.MethodPost, "", "/dashboard", 405, ""},
		{http.MethodPost, "", "/nope", 405, ""},
		{http.MethodPost, "", "/api/health", 405, ""},
		{http.MethodPost, "", "/register", 405, ""},
		{http.MethodGet, "", "/register", 200, ""},
		{http.MethodPost, "must", "/api/health", 405, ""},
		{http.MethodPost, "must", "/register", 405, ""},
		{http.MethodHead, "must", "/dashboard?x=1", 307, "/change-password"},
	}
	for _, c := range cases {
		response := request(server, c.method, c.target, c.user)
		assert.Equal(t, c.status, response.Code, "%s %s as %q: %d %q", c.method, c.target, c.user, response.Code, response.Header().Get("Location"))
		assert.Equal(t, c.location, response.Header().Get("Location"), "%s %s as %q: %d %q", c.method, c.target, c.user, response.Code, response.Header().Get("Location"))
		assert.False(t, c.method == http.MethodHead && response.Body.Len() != 0, "HEAD %s has a body", c.target)
	}
	body := request(server, http.MethodGet, "/register", "").Body.String()
	assert.Contains(t, body, "<title>Rejestracja | ATU Ekartoteka</title>", "GET /register must be the page: %s", body)
}

// A user who must change the password is never sent from the API to an HTML
// page: the endpoints the change needs keep working and the rest is refused.
func TestForcedPasswordChangeOnTheAPI(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	const refusal = `{"code":"password-change-required","message":"Password change required"}`
	cases := []struct {
		method, target string
		status         int
		body           string
	}{
		{http.MethodGet, "/api/health", 200, `{"status":"healthy"}`},
		{http.MethodPatch, "/api/account/profile", 200, `{"ok":true}`},
		{http.MethodGet, "/api/dashboard/summary", 403, refusal},
		{http.MethodGet, "/api/admin/users", 403, refusal},
		{http.MethodGet, "/api/nope", 403, refusal},
		{http.MethodPost, "/api/dashboard/summary", 403, refusal},
	}
	for _, c := range cases {
		response := request(server, c.method, c.target, "must")
		assert.Equal(t, c.status, response.Code, "%s %s: %d %s", c.method, c.target, response.Code, response.Body.String())
		assert.JSONEq(t, c.body, response.Body.String(), "%s %s: %d %s", c.method, c.target, response.Code, response.Body.String())
		assert.Empty(t, response.Header().Get("Location"), "%s %s: %d %s", c.method, c.target, response.Code, response.Body.String())
		assert.True(t, strings.HasPrefix(response.Header().Get("Content-Type"), "application/json"), "%s %s: content type %q", c.method, c.target, response.Header().Get("Content-Type"))
	}
	// Without the flag the same calls reach their own access policy.
	got := request(server, http.MethodGet, "/api/dashboard/summary", "tenant").Code
	assert.Equal(t, 200, got, "tenant: %d", got)
	got = request(server, http.MethodGet, "/api/admin/users", "tenant").Code
	assert.Equal(t, 403, got, "tenant on an admin route: %d", got)
}

// An API client must not get the HTML shell for a mistyped path.
func TestUnknownAPIPath(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	for _, c := range []struct{ method, target, user string }{
		{http.MethodGet, "/api/nope", ""},
		{http.MethodGet, "/api", ""},
		{http.MethodPost, "/api/admin/nope", "tenant"},
		{http.MethodGet, "/api/logo.png", ""},
	} {
		response := request(server, c.method, c.target, c.user)
		assert.Equal(t, 404, response.Code, "%s %s: %d %q %s", c.method, c.target, response.Code, response.Header().Get("Content-Type"), response.Body.String())
		assert.JSONEq(t, `{"code":"not-found","message":"Not found"}`, response.Body.String(), "%s %s: %d %q %s", c.method, c.target, response.Code, response.Header().Get("Content-Type"), response.Body.String())
		assert.True(t, strings.HasPrefix(response.Header().Get("Content-Type"), "application/json"), "%s %s: %d %q %s", c.method, c.target, response.Code, response.Header().Get("Content-Type"), response.Body.String())
		assert.NotEmpty(t, response.Header().Get("Content-Security-Policy"), "%s %s: no security headers", c.method, c.target)
	}
	// A page that does not exist is still the not-found page.
	body := request(server, http.MethodGet, "/apix", "").Body.String()
	assert.Contains(t, body, "Strona nie znaleziona", "/apix: %s", body)
}

func TestStaticFiles(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	cases := []struct {
		target       string
		status       int
		cacheControl string
		body         string
	}{
		{"/assets/index-abc.js", 200, "public, max-age=31536000, immutable", "console.log(1)"},
		{"/assets/missing.js", 404, "", "Not Found\n"},
		{"/fonts/Geist-Bold.ttf", 200, "public, max-age=0", "font"},
		{"/logo.png", 200, "public, max-age=0", "png"},
		{"/robots.txt", 200, "public, max-age=0, must-revalidate", "User-Agent: *\nAllow: /\nDisallow: /api/\nDisallow: /dashboard\nDisallow: /admin\n\n"},
	}
	for _, c := range cases {
		response := request(server, http.MethodGet, c.target, "")
		assert.Equal(t, c.status, response.Code, "%s: %d %q %q", c.target, response.Code, response.Header().Get("Cache-Control"), response.Body.String())
		assert.Equal(t, c.cacheControl, response.Header().Get("Cache-Control"), "%s: %d %q %q", c.target, response.Code, response.Header().Get("Cache-Control"), response.Body.String())
		assert.Equal(t, c.body, response.Body.String(), "%s: %d %q %q", c.target, response.Code, response.Header().Get("Cache-Control"), response.Body.String())
	}

	favicon := request(server, http.MethodGet, "/favicon.ico", "")
	assert.Equal(t, 200, favicon.Code, "favicon: %d %s %d bytes", favicon.Code, favicon.Header().Get("Content-Type"), favicon.Body.Len())
	assert.Equal(t, "image/x-icon", favicon.Header().Get("Content-Type"), "favicon: %d %s %d bytes", favicon.Code, favicon.Header().Get("Content-Type"), favicon.Body.Len())
	assert.Equal(t, 22301, favicon.Body.Len(), "favicon: %d %s %d bytes", favicon.Code, favicon.Header().Get("Content-Type"), favicon.Body.Len())
	got := request(server, http.MethodGet, "/robots.txt", "").Header().Get("Content-Type")
	assert.Equal(t, "text/plain", got, "robots content type %q", got)
	for _, target := range []string{"/.secret", "/index.html", "/assets/../.secret"} {
		response := request(server, http.MethodGet, target, "")
		assert.Equal(t, 404, response.Code, "%s must not be served: %d", target, response.Code)
		assert.NotContains(t, response.Body.String(), "hidden", "%s must not be served: %d", target, response.Code)
	}
}

func TestPagePattern(t *testing.T) {
	t.Parallel()
	shell := webshell.New(webshell.Config{WebDir: t.TempDir()}, fakeStores{}, fakeStores{}, logging.New("webshell"))
	cases := map[string]string{
		"/login":                        "GET /login",
		"/login?callbackUrl=/dashboard": "GET /login",
		"/admin/apartments/cmiqi2top0006x0ko1234abcd": "GET /admin/apartments/:hoaId",
		"/admin/apartments/h1/a1":                     "GET /admin/apartments/:hoaId/:apartmentId",
		"/dashboard/votings/confirm/abc":              "GET /dashboard/votings/confirm/:token",
		"/":                                           "GET /",
		"/no-such-page":                               "",
	}
	for target, want := range cases {
		got := shell.Pattern(httptest.NewRequest(http.MethodGet, target, nil))
		assert.Equal(t, want, got, "%s: %q, want %q", target, got, want)
	}
}

func TestShellAnswersOnlyGetAndHead(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	for _, tc := range []struct {
		method, path string
	}{
		{http.MethodPost, "/login"},
		{http.MethodPut, "/forgot-password"},
		{http.MethodDelete, "/"},
		{http.MethodPost, "/robots.txt"},
	} {
		response := request(server, tc.method, tc.path, "")
		assert.Equal(t, http.StatusMethodNotAllowed, response.Code, "%s %s: %d Allow=%q body=%q", tc.method, tc.path, response.Code,
			response.Header().Get("Allow"), response.Body.String())
		assert.Equal(t, "GET, HEAD", response.Header().Get("Allow"), "%s %s: %d Allow=%q body=%q", tc.method, tc.path, response.Code,
			response.Header().Get("Allow"), response.Body.String())
		assert.Equal(t, 0, response.Body.Len(), "%s %s: %d Allow=%q body=%q", tc.method, tc.path, response.Code,
			response.Header().Get("Allow"), response.Body.String())
	}

	head := request(server, http.MethodHead, "/login", "")
	assert.Equal(t, http.StatusOK, head.Code, "HEAD /login: %d body %q", head.Code, head.Body.String())
	assert.Equal(t, 0, head.Body.Len(), "HEAD /login: %d body %q", head.Code, head.Body.String())
}

func TestBrowserTelemetryIsAnnouncedOnlyWhenOn(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.html"), []byte(indexHTML), 0o600))
	for _, on := range []bool{true, false} {
		shell := webshell.New(webshell.Config{WebDir: dir, BrowserTelemetry: on}, fakeStores{}, fakeStores{}, logging.New("webshell"))
		router := httpx.NewRouter(fakeStores{}, fakeStores{}, logging.New("test"))
		webshell.Register(router, shell)
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/login", nil))
		announced := strings.Contains(recorder.Body.String(), `<meta name="browser-telemetry" content="/api/telemetry"/>`)
		assert.Equal(t, on, announced, "on=%v: %s", on, recorder.Body.String())
	}
}
