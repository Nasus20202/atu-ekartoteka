package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/httpapi"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/usecase"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

type fakeAuth struct{}

func (fakeAuth) Authenticate(r *http.Request) (httpx.Identity, bool) {
	id := r.Header.Get("X-Test-User")
	if id == "" {
		return httpx.Identity{}, false
	}
	return httpx.Identity{UserID: id}, true
}

type fakeAdmins struct{}

func (fakeAdmins) HasAdminAccess(_ context.Context, userID string) (bool, error) {
	return userID == "admin-1", nil
}

func call(router *httpx.Router, method, path, user, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	if user != "" {
		request.Header.Set("X-Test-User", user)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestSettingsAndPrivacyEndpoints(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	if _, err := db.Writer().Exec(ctx, `DELETE FROM "AppSettings"`); err != nil {
		t.Fatal(err)
	}
	service := &usecase.Service{Settings: settingsstore.NewSettings(db), Logger: logging.New, Now: time.Now}
	router := httpx.NewRouter(fakeAuth{}, fakeAdmins{}, logging.New("test"))
	httpapi.Register(router, httpapi.Deps{Service: service})

	// The public policy is readable signed out, and null before publishing.
	rec := call(router, "GET", "/api/privacy", "", "")
	if rec.Code != http.StatusOK || !httpxtest.JSONEqual(rec.Body.String(), `{"privacyPolicy":null}`) {
		t.Errorf("public privacy: %d %s", rec.Code, rec.Body.String())
	}
	if rec := call(router, "GET", "/api/admin/settings", "tenant-1", ""); rec.Code != http.StatusForbidden {
		t.Errorf("tenant settings: %d, want 403", rec.Code)
	}

	rec = call(router, "PUT", "/api/admin/settings", "admin-1",
		`{"tenantHistoryYearsBack":4,"privacyPolicy":"Tekst"}`)
	if rec.Code != http.StatusOK || !httpxtest.JSONEqual(rec.Body.String(), `{"privacyPolicy":"Tekst","tenantHistoryYearsBack":4}`) {
		t.Errorf("update: %d %s", rec.Code, rec.Body.String())
	}

	rec = call(router, "GET", "/api/privacy", "", "")
	if !httpxtest.JSONEqual(rec.Body.String(), `{"privacyPolicy":"Tekst"}`) {
		t.Errorf("privacy after save: %s", rec.Body.String())
	}
	rec = call(router, "GET", "/api/admin/settings", "admin-1", "")
	if !httpxtest.JSONEqual(rec.Body.String(), `{"tenantHistoryYearsBack":4,"privacyPolicy":"Tekst"}`) {
		t.Errorf("settings: %s", rec.Body.String())
	}

	// Placeholders are refused with the root message, through the code body.
	rec = call(router, "PATCH", "/api/admin/settings", "admin-1", `{"privacyPolicy":"[[x]]"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), settings.UnresolvedPlaceholdersMessage) {
		t.Errorf("placeholders: %d %s", rec.Code, rec.Body.String())
	}

	// Clearing the text unpublishes, and the answer keeps the null.
	rec = call(router, "PATCH", "/api/admin/settings", "admin-1", `{"privacyPolicy":" "}`)
	if rec.Code != http.StatusOK || !httpxtest.JSONEqual(rec.Body.String(), `{"privacyPolicy":null}`) {
		t.Errorf("unpublish: %d %s", rec.Code, rec.Body.String())
	}
	rec = call(router, "GET", "/api/privacy-policy", "", "")
	if !httpxtest.JSONEqual(rec.Body.String(), `{"privacyPolicy":null}`) {
		t.Errorf("alias privacy: %s", rec.Body.String())
	}
}

func TestSettingsHandlersOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	service := &usecase.Service{Settings: settingsstore.NewSettings(db), Logger: logging.New, Now: time.Now}
	router := httpx.NewRouter(fakeAuth{}, fakeAdmins{}, logging.New("test"))
	httpapi.Register(router, httpapi.Deps{Service: service})

	cancelled := func(method, path, body string) *httptest.ResponseRecorder {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		req := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(ctx)
		req.Header.Set("X-Test-User", "admin-1")
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	if rec := cancelled(http.MethodGet, "/api/privacy", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("privacy cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	}
	if rec := cancelled(http.MethodGet, "/api/admin/settings", ""); rec.Code != http.StatusInternalServerError {
		t.Errorf("all cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	}
	if rec := cancelled(http.MethodPatch, "/api/admin/settings", `{"tenantHistoryYearsBack":3}`); rec.Code != http.StatusInternalServerError {
		t.Errorf("update cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	}
}
