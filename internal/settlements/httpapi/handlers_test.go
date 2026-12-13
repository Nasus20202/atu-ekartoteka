package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/httpapi"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"

	"github.com/stretchr/testify/require"
)

type tenantAuth struct{}

func (tenantAuth) Authenticate(r *http.Request) (httpx.Identity, bool) {
	if user := r.Header.Get("X-Test-User"); user != "" {
		return httpx.Identity{UserID: user}, true
	}
	return httpx.Identity{}, false
}

func setupTenantSettlements(t *testing.T) http.Handler {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('tenant-1', 't@example.com', 'TENANT', 'APPROVED', $1)`, now)
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('pending-1', 'p@example.com', 'TENANT', 'PENDING', $1)`, now)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', $1)`, now)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('apt-1', '1', 'h1', 'tenant-1', true, 'apt-1', 'apt-1', $1)`, now)

	service := &usecase.Service{
		Users:       userstore.NewUsers(db),
		Settings:    settingsstore.NewSettings(db),
		Apartments:  apartmentsstore.NewApartments(db),
		Settlements: settlementsstore.NewSettlements(db),
		Logger:      logging.New,
	}
	router := httpx.NewRouter(tenantAuth{}, httpx.DenyAdminChecker{}, zap.NewNop())
	httpapi.Register(router, httpapi.Deps{Service: service})
	return router
}

func getSettlements(t *testing.T, handler http.Handler, path, user string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if user != "" {
		req.Header.Set("X-Test-User", user)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestTenantSettlementHandlers(t *testing.T) {
	handler := setupTenantSettlements(t)

	rec := getSettlements(t, handler, "/api/settlements/default-apartment", "tenant-1")
	require.Equal(t, http.StatusOK, rec.Code, "default apartment: %d %s", rec.Code, rec.Body.String())
	require.True(t, strings.Contains(rec.Body.String(), "apt-1"), "default apartment: %d %s", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler, "/api/settlements/default-apartment", "pending-1")
	assert.Equal(t, http.StatusForbidden, rec.Code, "pending default: %d %s, want 403", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler, "/api/settlements/apartments/apt-1", "tenant-1")
	require.Equal(t, http.StatusOK, rec.Code, "apartment settlements: %d %s", rec.Code, rec.Body.String())
	require.True(t, strings.Contains(rec.Body.String(), "apt-1"), "apartment settlements: %d %s", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler,
		"/api/settlements/apartments/apt-1?meter=MW1&readingSort=startDate&readingOrder=desc", "tenant-1")
	assert.Equal(t, http.StatusOK, rec.Code, "selection query: %d %s", rec.Code, rec.Body.String())

	// A selected record that does not exist is outside the scope: 404.
	rec = getSettlements(t, handler, "/api/settlements/apartments/apt-1?period=missing", "tenant-1")
	assert.Equal(t, http.StatusNotFound, rec.Code, "missing selection: %d %s, want 404", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler, "/api/settlements/apartments/foreign", "tenant-1")
	assert.Equal(t, http.StatusNotFound, rec.Code, "foreign apartment: %d %s, want 404", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler, "/api/settlements/apartments/apt-1", "pending-1")
	assert.Equal(t, http.StatusForbidden, rec.Code, "pending settlements: %d %s, want 403", rec.Code, rec.Body.String())

	rec = getSettlements(t, handler, "/api/settlements/default-apartment", "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "anonymous: %d, want 401", rec.Code)
}
