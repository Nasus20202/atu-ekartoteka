package system_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/system"
)

type fakeDeps struct {
	databaseOK   bool
	readerDown   bool
	healthCalls  int
	adminExists  bool
	adminErr     error
	adminLookups int
}

func (f *fakeDeps) Check(context.Context) database.Health {
	f.healthCalls++
	health := database.Health{{Pool: "writer"}, {Pool: "reader-0"}}
	if !f.databaseOK {
		health[0].Err = errors.New("writer is down")
	}
	if f.readerDown {
		health[1].Err = errors.New("reader is down")
	}
	return health
}

func (f *fakeDeps) AdminExists(context.Context) (bool, error) {
	f.adminLookups++
	return f.adminExists, f.adminErr
}

func server(fake *fakeDeps, settings system.Settings) http.Handler {
	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, logging.New("test"))
	system.Register(router, system.Deps{Settings: settings, Health: fake, Admins: fake, NewLogger: logging.New})
	return router
}

func get(handler http.Handler, path string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

const isoTimestamp = `"\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z"`

func matches(t *testing.T, name, body, pattern string) {
	t.Helper()
	assert.True(t, regexp.MustCompile("^"+pattern+"$").MatchString(body), "%s: body %s does not match %s", name, body, pattern)
}

func TestHealthEndpoints(t *testing.T) {
	capture := logtest.Start(t)
	cases := []struct {
		name, path string
		databaseOK bool
		status     int
		body       string
	}{
		{"healthy", "/api/health", true, 200, `\{"status":"healthy","timestamp":` + isoTimestamp + `,"checks":\{"database":true,"application":true\}\}`},
		{"unhealthy", "/api/health", false, 503, `\{"status":"unhealthy","timestamp":` + isoTimestamp + `,"checks":\{"database":false,"application":true\}\}`},
		{"ready", "/api/health/readiness", true, 200, `\{"status":"ready","timestamp":` + isoTimestamp + `,"checks":\{"database":true\}\}`},
		{"not ready", "/api/health/readiness", false, 503, `\{"status":"not_ready","timestamp":` + isoTimestamp + `,"checks":\{"database":false\}\}`},
		{"alive", "/api/health/liveness", false, 200, `\{"status":"alive","timestamp":` + isoTimestamp + `\}`},
	}
	for _, c := range cases {
		fake := &fakeDeps{databaseOK: c.databaseOK}
		response := get(server(fake, system.Settings{}), c.path)
		assert.Equal(t, c.status, response.Code, "%s: status %d", c.name, response.Code)
		matches(t, c.name, response.Body.String(), c.body)
		assert.True(t, strings.HasPrefix(response.Header().Get("Content-Type"), "application/json"), "%s: content type %q", c.name, response.Header().Get("Content-Type"))
		wantCalls := 1
		if c.name == "alive" {
			wantCalls = 0 // liveness does not check external dependencies
		}
		assert.Equal(t, wantCalls, fake.healthCalls, "%s: %d database checks", c.name, fake.healthCalls)
	}

	health := capture.Find(t, "Database health check failed")
	readiness := capture.Find(t, "Database readiness check failed")
	assert.Equal(t, 1, len(health), "logs: %s", capture.String())
	assert.Equal(t, "api.health", health[0]["logger"], "logs: %s", capture.String())
	assert.Equal(t, "error", health[0]["level"], "logs: %s", capture.String())
	assert.Equal(t, 1, len(readiness), "logs: %s", capture.String())
	assert.Equal(t, "api.health.readiness", readiness[0]["logger"], "logs: %s", capture.String())
	// Which pool failed is in the log only.
	assert.Equal(t, "writer", readiness[0]["pool"], "pool detail: %v", readiness[0])
	assert.Equal(t, "writer is down", readiness[0]["error"].(map[string]any)["message"], "pool detail: %v", readiness[0])
}

// A reader that is down degrades readiness but does not fail it: reads
// fall back to the writer.
func TestAFailingReaderDegradesReadiness(t *testing.T) {
	capture := logtest.Start(t)
	response := get(server(&fakeDeps{databaseOK: true, readerDown: true}, system.Settings{}), "/api/health/readiness")
	assert.Equal(t, http.StatusOK, response.Code, "status %d", response.Code)
	matches(t, "reader down", response.Body.String(), `\{"status":"degraded","timestamp":`+isoTimestamp+`,"checks":\{"database":true\}\}`)
	failed := capture.Find(t, "Database readiness check failed")
	assert.Equal(t, 1, len(failed), "log: %s", capture.String())
	assert.Equal(t, "reader-0", failed[0]["pool"], "log: %s", capture.String())
}

func TestTracking(t *testing.T) {
	logtest.Start(t)
	response := get(server(&fakeDeps{}, system.Settings{TrackingScript: "window.tracked = true;"}), "/api/tracking")
	assert.Equal(t, 200, response.Code, "snippet: %d %q", response.Code, response.Body.String())
	assert.Equal(t, "window.tracked = true;", response.Body.String(), "snippet: %d %q", response.Code, response.Body.String())
	assert.Equal(t, "text/javascript; charset=utf-8", response.Header().Get("Content-Type"), "headers: %v", response.Header())
	assert.Equal(t, "public, max-age=3600", response.Header().Get("Cache-Control"), "headers: %v", response.Header())

	empty := get(server(&fakeDeps{}, system.Settings{}), "/api/tracking")
	assert.Equal(t, 200, empty.Code, "unset TRACKING_SCRIPT: %d %q", empty.Code, empty.Body.String())
	assert.Equal(t, 0, empty.Body.Len(), "unset TRACKING_SCRIPT: %d %q", empty.Code, empty.Body.String())
}

func TestConfigEndpoints(t *testing.T) {
	logtest.Start(t)
	cases := []struct {
		name, path string
		settings   system.Settings
		body       string
	}{
		{"turnstile enabled", "/api/config/turnstile", system.Settings{TurnstileSiteKey: "site", TurnstileSecretKey: "secret"}, `{"siteKey":"site","enabled":true}`},
		{"turnstile without the secret key", "/api/config/turnstile", system.Settings{TurnstileSiteKey: "site"}, `{"siteKey":"site","enabled":false}`},
		{"turnstile without a site key", "/api/config/turnstile", system.Settings{TurnstileSecretKey: "secret"}, `{"siteKey":null,"enabled":false}`},
		{"google enabled", "/api/config/google", system.Settings{GoogleClientID: "client-id", GoogleClientSecret: "client-secret"}, `{"enabled":true}`},
		{"google without the client id", "/api/config/google", system.Settings{GoogleClientSecret: "client-secret"}, `{"enabled":false}`},
		{"google without the secret", "/api/config/google", system.Settings{GoogleClientID: "client-id"}, `{"enabled":false}`},
		{"google without both", "/api/config/google", system.Settings{}, `{"enabled":false}`},
	}
	for _, c := range cases {
		response := get(server(&fakeDeps{}, c.settings), c.path)
		assert.Equal(t, 200, response.Code, "%s: %d %s", c.name, response.Code, response.Body.String())
		assert.JSONEq(t, c.body, response.Body.String(), "%s: %d %s", c.name, response.Code, response.Body.String())
		assert.Equal(t, "public, max-age=300", response.Header().Get("Cache-Control"), "%s: cache control %q", c.name, response.Header().Get("Cache-Control"))
	}
}

func TestSetupCheck(t *testing.T) {
	capture := logtest.Start(t)

	none := &fakeDeps{}
	response := get(server(none, system.Settings{}), "/api/setup/check")
	assert.Equal(t, 200, response.Code, "no admin: %d %s", response.Code, response.Body.String())
	assert.JSONEq(t, `{"needsSetup":true,"hasAdmin":false}`, response.Body.String(), "no admin: %d %s", response.Code, response.Body.String())
	assert.Equal(t, 1, none.adminLookups, "no admin: %d %s", response.Code, response.Body.String())

	response = get(server(&fakeDeps{adminExists: true}, system.Settings{}), "/api/setup/check")
	assert.Equal(t, 200, response.Code, "admin exists: %d %s", response.Code, response.Body.String())
	assert.JSONEq(t, `{"needsSetup":false,"hasAdmin":true}`, response.Body.String(), "admin exists: %d %s", response.Code, response.Body.String())

	checked := capture.Find(t, "Checked if admin user exists")
	assert.Equal(t, 2, len(checked), "info logs: %s", capture.String())
	assert.Equal(t, false, checked[0]["adminExists"], "info logs: %s", capture.String())
	assert.Equal(t, true, checked[1]["adminExists"], "info logs: %s", capture.String())
	assert.Equal(t, "api.setup-check", checked[0]["logger"], "info logs: %s", capture.String())

	response = get(server(&fakeDeps{adminErr: errors.New("Connection timeout")}, system.Settings{}), "/api/setup/check")
	assert.Equal(t, 500, response.Code, "database error: %d %s", response.Code, response.Body.String())
	assert.JSONEq(t, `{"code":"failed","message":"Failed to check the setup state"}`, response.Body.String(), "database error: %d %s", response.Code, response.Body.String())
	failed := capture.Find(t, "Failed to check admin existence")
	assert.Equal(t, 1, len(failed), "error log: %s", capture.String())
	assert.Equal(t, "error", failed[0]["level"], "error log: %s", capture.String())
	assert.Equal(t, "Connection timeout", failed[0]["error"].(map[string]any)["message"], "error log: %s", capture.String())
}

func TestMethods(t *testing.T) {
	logtest.Start(t)
	handler := server(&fakeDeps{databaseOK: true}, system.Settings{})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/health", nil))
	assert.Equal(t, http.StatusMethodNotAllowed, recorder.Code, "POST /api/health: %d", recorder.Code)
}
