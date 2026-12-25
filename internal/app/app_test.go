package app

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

// Every route of the server with its access policy. A new route must be
// added here, which makes its policy a reviewed decision.
const wantRoutes = `METHOD  PATH                                                       POLICY  NOTES
GET     /api/account/me                                            User    
PATCH   /api/account/profile                                       User    
POST    /api/account/totp/confirm                                  User    
POST    /api/account/totp/disable                                  User    
POST    /api/account/totp/recovery-codes                           User    
POST    /api/account/totp/setup                                    User    
POST    /api/account/verification                                  User    
GET     /api/admin/apartments                                      Admin   
PATCH   /api/admin/apartments                                      Admin   
GET     /api/admin/apartments/:hoaId/:apartmentId                  Admin   
GET     /api/admin/hoa                                             Admin   
PATCH   /api/admin/hoa                                             Admin   
GET     /api/admin/hoa/notices                                     Admin   logs: Unauthorized HOA notices attempt
POST    /api/admin/import                                          Admin   
POST    /api/admin/import/settlements                              Admin   logs: Unauthorized settlement import attempt
POST    /api/admin/import/settlements/preview                      Admin   logs: Unauthorized settlement preview attempt
POST    /api/admin/import/validate                                 Admin   
GET     /api/admin/settings                                        Admin   
PATCH   /api/admin/settings                                        Admin   
PUT     /api/admin/settings                                        Admin   
GET     /api/admin/stats                                           Admin   
GET     /api/admin/unassigned-apartments                           Admin   
GET     /api/admin/users                                           Admin   
PATCH   /api/admin/users                                           Admin   
POST    /api/admin/users                                           Admin   
POST    /api/admin/users/bulk-assign                               Admin   
POST    /api/admin/users/bulk-create                               Admin   
GET     /api/admin/votings                                         Admin   
POST    /api/admin/votings                                         Admin   
DELETE  /api/admin/votings/:votingId                               Admin   
GET     /api/admin/votings/:votingId                               Admin   
PUT     /api/admin/votings/:votingId                               Admin   
GET     /api/admin/votings/:votingId/apartments                    Admin   
POST    /api/admin/votings/:votingId/meeting-ballots               Admin   
DELETE  /api/admin/votings/:votingId/meeting-ballots/:apartmentId  Admin   
POST    /api/admin/votings/:votingId/notify                        Admin   
POST    /api/admin/votings/:votingId/status                        Admin   
GET     /api/auth/callback/google                                  Public  
POST    /api/auth/email/verify                                     Public  
GET     /api/auth/google                                           Public  
POST    /api/auth/login                                            Public  
POST    /api/auth/logout                                           Public  
POST    /api/auth/password/forgot                                  Public  
POST    /api/auth/password/reset                                   Public  
POST    /api/auth/register                                         Public  
GET     /api/auth/session                                          Public  
POST    /api/auth/session                                          Public  
GET     /api/charges/apartments/:apartmentId                       User    
GET     /api/charges/overview                                      User    
GET     /api/config/google                                         Public  
GET     /api/config/turnstile                                      Public  
GET     /api/dashboard/charge-totals                               User    
GET     /api/dashboard/context                                     User    
GET     /api/dashboard/monthly-charges                             User    
GET     /api/dashboard/user                                        User    
GET     /api/dashboard/votings                                     User    
GET     /api/health                                                Public  
GET     /api/health/liveness                                       Public  
GET     /api/health/readiness                                      Public  
GET     /api/payments/apartments/:apartmentId/:year                User    
GET     /api/payments/overview                                     User    
GET     /api/privacy                                               Public  
GET     /api/privacy-policy                                        Public  
GET     /api/settlements/apartments/:apartmentId                   User    
GET     /api/settlements/default-apartment                         User    
GET     /api/setup/check                                           Public  
POST    /api/telemetry/logs                                        Public  
POST    /api/telemetry/traces                                      Public  
GET     /api/tracking                                              Public  
GET     /api/version                                               Public  
GET     /api/votings                                               User    
GET     /api/votings/:votingId                                     User    
POST    /api/votings/:votingId/:action                             User    
GET     /api/votings/awaiting                                      User    
GET     /api/votings/confirm/:token                                User    
GET     /swagger                                                   Admin   
GET     /swagger/*rest                                             Admin   
`

// No mutation may live outside /api/: page URLs are GET pages only, and
// static files are served by the shell, never as routes.
func TestNoMutationsOutsideAPI(t *testing.T) {
	routes, err := Routes(context.Background(), config.FromEnv(func(string) string { return "" }))
	require.NoError(t, err)
	for _, route := range routes {
		switch route.Method {
		case "POST", "PUT", "PATCH", "DELETE":
			assert.True(t, strings.HasPrefix(route.Path, "/api/"), "mutation outside /api/: %s %s", route.Method, route.Path)
		}
		assert.NotEqual(t, "/favicon.ico", route.Path, "static file registered as a route: %s", route.Path)
		assert.NotEqual(t, "/robots.txt", route.Path, "static file registered as a route: %s", route.Path)
	}
}

func TestRoutesListing(t *testing.T) {
	var out bytes.Buffer
	err := PrintRoutes(context.Background(), config.FromEnv(func(string) string { return "" }), &out)
	require.NoError(t, err)
	assert.Equal(t, wantRoutes, out.String(), "routes changed:\n%s", out.String())
}

func TestInvalidPoolSettingsAreReportedOnce(t *testing.T) {
	capture := logtest.Start(t)
	cfg := config.FromEnv(func(key string) string {
		return map[string]string{"DATABASE_POOL_MAX": "1e1", "DATABASE_POOL_CONNECTION_TIMEOUT_MS": "3000"}[key]
	})
	warnIgnoredSettings(cfg, logging.New("config"))

	entries := capture.Entries(t)
	assert.Len(t, entries, 1, "warnings: %s", capture.String())
	assert.Equal(t, "warn", entries[0]["level"], "warnings: %s", capture.String())
	assert.Equal(t, "DATABASE_POOL_MAX", entries[0]["variable"], "warnings: %s", capture.String())
	assert.InDelta(t, float64(0), entries[0]["default"], 1e-9, "warnings: %s", capture.String())
	assert.NotContains(t, capture.String(), "1e1", "the rejected value is not logged")
}

func TestMainUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"unknown"}, {"serve", "extra"}, {"migrate", "down"}, {"status"}} {
		var stdout, stderr bytes.Buffer
		code := Main(context.Background(), args, &stdout, &stderr)
		assert.Equal(t, exitUsage, code, "%v: code %d, stderr %q", args, code, stderr.String())
		assert.Contains(t, stderr.String(), "Usage: ekartoteka", "%v: code %d, stderr %q", args, code, stderr.String())
	}
}

func TestMigrateCommand(t *testing.T) {
	logtest.Start(t)
	target := dbtest.NewEmpty(t)
	cfg := config.FromEnv(func(key string) string {
		return map[string]string{"DATABASE_URL": target.URL}[key]
	})

	var pending bytes.Buffer
	err := MigrationStatus(context.Background(), cfg, &pending)
	require.NoError(t, err)
	assert.True(t, regexp.MustCompile(`(?m)^20261213000000_baseline\s+pending$`).MatchString(pending.String()), "status before: %s", pending.String())

	var first bytes.Buffer
	err = Migrate(context.Background(), cfg, &first)
	require.NoError(t, err)
	assert.Contains(t, first.String(), "Applied migration 20261213000000_baseline", "first run: %s", first.String())
	assert.Contains(t, first.String(), "All migrations have been successfully applied.", "first run: %s", first.String())

	var second bytes.Buffer
	err = Migrate(context.Background(), cfg, &second)
	require.NoError(t, err, "second run: %v %s", err, second.String())
	assert.Contains(t, second.String(), "No pending migrations to apply.", "second run: %v %s", err, second.String())

	var applied bytes.Buffer
	err = MigrationStatus(context.Background(), cfg, &applied)
	require.NoError(t, err, "status after: %v %s", err, applied.String())
	assert.NotContains(t, applied.String(), "pending", "status after: %v %s", err, applied.String())
	assert.Regexp(t, `(?m)^20261213000000_baseline\s+\d{4}-\d\d-\d\d \d\d:\d\d:\d\d$`, applied.String(), "status after: %v %s", err, applied.String())
}

// The server with the stand-ins, for a caller without a session.
func TestServerWithStandIns(t *testing.T) {
	logtest.Start(t)
	shared := dbtest.Shared(t)
	cfg := config.FromEnv(func(key string) string {
		return map[string]string{
			"DATABASE_URL":        shared.URL,
			"WEB_DIR":             t.TempDir(),
			"E2E_ALLOW_FIXED_NOW": "true",
			"TRACKING_SCRIPT":     "window.tracked = true;",
		}[key]
	})
	parts, err := buildParts(cfg, shared.DB, newShared())
	require.NoError(t, err)
	router := NewRouter(cfg, shared.DB, parts, Telemetry{})

	cases := []struct {
		path     string
		status   int
		location string
		contains string
	}{
		{"/api/health/readiness", 200, "", `"status":"ready"`},
		{"/api/health", 200, "", `"checks":{"database":true,"application":true}`},
		{"/api/setup/check", 200, "", `{"needsSetup":true,"hasAdmin":false}`},
		{"/api/tracking", 200, "", "window.tracked = true;"},
		{"/api/config/google", 200, "", `{"enabled":false}`},
		{"/login", 200, "", "<title>Logowanie | ATU Ekartoteka</title>"},
		{"/dashboard", 307, "/login?callbackUrl=%2Fdashboard", ""},
		{"/nope", 404, "", "<title>Strona nie znaleziona | ATU Ekartoteka</title>"},
		{"/robots.txt", 200, "", "Disallow: /api/"},
	}
	for _, c := range cases {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, c.path, nil))
		assert.Equal(t, c.status, recorder.Code, "%s: %d %q %s", c.path, recorder.Code, recorder.Header().Get("Location"), recorder.Body.String())
		assert.Equal(t, c.location, recorder.Header().Get("Location"), "%s: %d %q %s", c.path, recorder.Code, recorder.Header().Get("Location"), recorder.Body.String())
		assert.Contains(t, recorder.Body.String(), c.contains, "%s: %d %q %s", c.path, recorder.Code, recorder.Header().Get("Location"), recorder.Body.String())
		assert.Equal(t, "DENY", recorder.Header().Get("X-Frame-Options"), "%s: security headers missing", c.path)
		assert.NotEmpty(t, recorder.Header().Get("Content-Security-Policy"), "%s: security headers missing", c.path)
	}
}
