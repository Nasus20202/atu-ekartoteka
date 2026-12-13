package app

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Not parallel: it sets the package-level Version.
func TestVersionEndpointReturnsInjectedVersion(t *testing.T) {
	previous := Version
	Version = "0.12.0"
	defer func() { Version = previous }()

	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, zap.NewNop())
	registerVersion(router)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/version", nil))
	require.Equal(t, http.StatusOK, recorder.Code, "status = %d, want 200", recorder.Code)
	body := recorder.Body.String()
	assert.JSONEq(t, `{"version":"0.12.0"}`, body, "body = %s", body)
}

// Not parallel: it sets the package-level Version.
func TestVersionCommandPrintsVersion(t *testing.T) {
	previous := Version
	Version = "0.12.0"
	defer func() { Version = previous }()

	var stdout, stderr bytes.Buffer
	code := Main(context.Background(), []string{"version"}, &stdout, &stderr)
	require.Equal(t, exitOK, code, "code = %d, stderr %q", code, stderr.String())
	assert.Equal(t, "0.12.0\n", stdout.String(), "stdout = %q", stdout.String())
}
