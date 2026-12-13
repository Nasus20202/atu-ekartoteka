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

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/httpapi"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"

	"github.com/stretchr/testify/require"
)

type authTenant struct{ userID string }

func (a authTenant) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: a.userID}, true
}

func setupTenantVotingHandlers(t *testing.T) http.Handler {
	return setupVotingHandlersFor(t, "tenant-1", false)
}

func setupVotingHandlersFor(t *testing.T, userID string, withRecover bool) http.Handler {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', $1)`, now)
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('tenant-1', 'tenant@handlers.test', 'TENANT', 'APPROVED', $1)`, now)
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt") VALUES ('pending-1', 'pending@handlers.test', 'TENANT', 'PENDING', $1)`, now)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('apt-1', '1', 'h1', 'tenant-1', true, 'apt-1', 'apt-1', $1)`, now)
	exec(`INSERT INTO "Voting" (id, "hoaId", title, status, "endsAt", "updatedAt") VALUES ('open-1', 'h1', 'Budżet', 'ACTIVE', $1, $1)`, now.AddDate(0, 0, 30))
	exec(`INSERT INTO "VotingQuestion" (id, "votingId", position, text) VALUES ('q1', 'open-1', 0, 'Czy budżet?')`)

	service := &usecase.Service{
		Votings:  votingstore.NewVotings(db),
		Accounts: accountAccess{users: userstore.NewUsers(db)},
		Mail:     email.NewService(email.Config{}, zap.NewNop()),
		Logger:   logging.New,
	}
	router := httpx.NewRouter(authTenant{userID: userID}, adminChecker{admin: false}, zap.NewNop())
	if withRecover {
		router.Use(httpx.Recover(zap.NewNop(), nil))
	}
	httpapi.Register(router, httpapi.Deps{Service: service})
	return router
}

func callTenant(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestVotingTenantHandlers(t *testing.T) {
	server := setupTenantVotingHandlers(t)

	for _, path := range []string{
		"/api/votings",
		"/api/votings/open-1",
		"/api/dashboard/votings",
		"/api/votings/awaiting",
	} {
		rec := callTenant(t, server, path)
		assert.Equal(t, http.StatusOK, rec.Code, "GET %s: %d %s", path, rec.Code, rec.Body.String())
	}

	detail := callTenant(t, server, "/api/votings/open-1")
	assert.Contains(t, detail.Body.String(), "Budżet", "detail body = %s", detail.Body.String())
	assert.Contains(t, detail.Body.String(), "Czy budżet?", "detail body = %s", detail.Body.String())

	awaiting := callTenant(t, server, "/api/votings/awaiting")
	assert.Contains(t, awaiting.Body.String(), `"count":1`, "awaiting body = %s, want one open voting waiting", awaiting.Body.String())

	rec := callTenant(t, server, "/api/votings/missing")
	assert.Equal(t, http.StatusNotFound, rec.Code, "missing detail: %d %s, want 404", rec.Code, rec.Body.String())

	// An unknown confirmation link resolves to a failure result, not a 500.
	token := strings.Repeat("b", 43)
	rec = callTenant(t, server, "/api/votings/confirm/"+token)
	assert.Less(t, rec.Code, 500, "link resolve: %d %s", rec.Code, rec.Body.String())
}

func TestVotingTenantForbiddenAndAwaitingFailures(t *testing.T) {
	pending := setupVotingHandlersFor(t, "pending-1", false)
	rec := callTenant(t, pending, "/api/votings/open-1")
	assert.Equal(t, http.StatusForbidden, rec.Code, "pending detail: %d %s, want 403", rec.Code, rec.Body.String())
	rec = callTenant(t, pending, "/api/votings/awaiting")
	assert.Equal(t, http.StatusForbidden, rec.Code, "pending awaiting: %d %s, want 403", rec.Code, rec.Body.String())

	// A store failure behind the awaiting count panics; recovery stays
	// silent for a cancelled client (the documented abort path), so no
	// count body is answered.
	server := setupVotingHandlersFor(t, "tenant-1", true)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/votings/awaiting", nil).WithContext(ctx)
	rec = httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	assert.NotContains(t, rec.Body.String(), "count", "awaiting on cancelled context answered a count: %d %s", rec.Code, rec.Body.String())
}

func TestVoteActionDeclarationShapes(t *testing.T) {
	server := setupTenantVotingHandlers(t)
	token := strings.Repeat("c", 43)

	for _, body := range []string{`{"declared":"yes"}`, `{"declared":1}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/votings/confirm/"+token, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		server.ServeHTTP(rec, req)
		assert.Equal(t, http.StatusUnprocessableEntity, rec.Code, "confirm %s: %d %s, want 422 validation", body, rec.Code, rec.Body.String())
	}
	req := httptest.NewRequest(http.MethodPost, "/api/votings/confirm/"+token, strings.NewReader(`{}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "confirm {}: %d %s, want 400 declaration refusal", rec.Code, rec.Body.String())
}
