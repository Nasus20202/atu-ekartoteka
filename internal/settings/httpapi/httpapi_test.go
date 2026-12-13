package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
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
	_, err := db.Writer().Exec(ctx, `DELETE FROM "AppSettings"`)
	require.NoError(t, err)
	service := &usecase.Service{Settings: settingsstore.NewSettings(db), Logger: logging.New, Now: time.Now}
	router := httpx.NewRouter(fakeAuth{}, fakeAdmins{}, logging.New("test"))
	httpapi.Register(router, httpapi.Deps{Service: service})

	// The public policy is readable signed out, and null before publishing.
	rec := call(router, "GET", "/api/privacy", "", "")
	assert.Equal(t, http.StatusOK, rec.Code, "public privacy: %d %s", rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"privacyPolicy":null}`, rec.Body.String(), "public privacy: %d %s", rec.Code, rec.Body.String())
	rec = call(router, "GET", "/api/admin/settings", "tenant-1", "")
	assert.Equal(t, http.StatusForbidden, rec.Code, "tenant settings: %d, want 403", rec.Code)

	rec = call(router, "PUT", "/api/admin/settings", "admin-1",
		`{"tenantHistoryYearsBack":4,"privacyPolicy":"Tekst"}`)
	assert.Equal(t, http.StatusOK, rec.Code, "update: %d %s", rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"privacyPolicy":"Tekst","tenantHistoryYearsBack":4}`, rec.Body.String(), "update: %d %s", rec.Code, rec.Body.String())

	rec = call(router, "GET", "/api/privacy", "", "")
	assert.JSONEq(t, `{"privacyPolicy":"Tekst"}`, rec.Body.String(), "privacy after save: %s", rec.Body.String())
	rec = call(router, "GET", "/api/admin/settings", "admin-1", "")
	assert.JSONEq(t, `{"tenantHistoryYearsBack":4,"privacyPolicy":"Tekst"}`, rec.Body.String(), "settings: %s", rec.Body.String())

	// Placeholders are refused with the root message, through the code body.
	rec = call(router, "PATCH", "/api/admin/settings", "admin-1", `{"privacyPolicy":"[[x]]"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "placeholders: %d %s", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), settings.UnresolvedPlaceholdersMessage), "placeholders: %d %s", rec.Code, rec.Body.String())

	// Clearing the text unpublishes, and the answer keeps the null.
	rec = call(router, "PATCH", "/api/admin/settings", "admin-1", `{"privacyPolicy":" "}`)
	assert.Equal(t, http.StatusOK, rec.Code, "unpublish: %d %s", rec.Code, rec.Body.String())
	assert.JSONEq(t, `{"privacyPolicy":null}`, rec.Body.String(), "unpublish: %d %s", rec.Code, rec.Body.String())
	rec = call(router, "GET", "/api/privacy-policy", "", "")
	assert.JSONEq(t, `{"privacyPolicy":null}`, rec.Body.String(), "alias privacy: %s", rec.Body.String())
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
	rec := cancelled(http.MethodGet, "/api/privacy", "")
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "privacy cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	rec = cancelled(http.MethodGet, "/api/admin/settings", "")
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "all cancelled: %d %s, want 500", rec.Code, rec.Body.String())
	rec = cancelled(http.MethodPatch, "/api/admin/settings", `{"tenantHistoryYearsBack":3}`)
	assert.Equal(t, http.StatusInternalServerError, rec.Code, "update cancelled: %d %s, want 500", rec.Code, rec.Body.String())
}
