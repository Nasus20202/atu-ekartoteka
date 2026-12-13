package app

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
)

func TestVersionEndpointReturnsInjectedVersion(t *testing.T) {
	previous := Version
	Version = "0.12.0"
	defer func() { Version = previous }()

	router := httpx.NewRouter(httpx.AnonymousAuthenticator{}, httpx.DenyAdminChecker{}, zap.NewNop())
	registerVersion(router)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/version", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if body := recorder.Body.String(); !httpxtest.JSONEqual(body, `{"version":"0.12.0"}`) {
		t.Errorf("body = %s", body)
	}
}

func TestVersionCommandPrintsVersion(t *testing.T) {
	previous := Version
	Version = "0.12.0"
	defer func() { Version = previous }()

	var stdout, stderr bytes.Buffer
	if code := Main(context.Background(), []string{"version"}, &stdout, &stderr); code != exitOK {
		t.Fatalf("code = %d, stderr %q", code, stderr.String())
	}
	if stdout.String() != "0.12.0\n" {
		t.Errorf("stdout = %q", stdout.String())
	}
}
