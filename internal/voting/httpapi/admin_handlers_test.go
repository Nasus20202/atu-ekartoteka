package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/httpapi"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

type accountAccess struct {
	users *userstore.Users
}

func (a accountAccess) FindAccess(ctx context.Context, userID string) (*auth.Access, error) {
	fields, err := a.users.FindSessionFields(ctx, userID)
	if err != nil || fields == nil {
		return nil, err
	}
	return &auth.Access{Role: fields.Role, Status: fields.Status}, nil
}

func (a accountAccess) FindContact(ctx context.Context, userID string) (*voting.AccountContact, error) {
	user, err := a.users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, err
	}
	return &voting.AccountContact{Email: user.Email, Name: user.Name}, nil
}

func setupAdminVotingHandlers(t *testing.T) http.Handler {
	t.Helper()
	return setupAdminVotingHandlersWith(t)
}

// setupAdminVotingHandlersWith is the same router with extra middleware, added
// before the routes so it wraps them.
func setupAdminVotingHandlersWith(t *testing.T, middleware ...gin.HandlerFunc) http.Handler {
	t.Helper()
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	exec := func(sql string, args ...any) {
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err, "seed: %v", err)
	}
	exec(`INSERT INTO public."HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA One', $1)`, now)
	exec(`INSERT INTO public."User" (id, email, role, status, "updatedAt") VALUES ('admin-1', 'admin@handlers.test', 'ADMIN', 'APPROVED', $1)`, now)
	exec(`INSERT INTO public."User" (id, email, role, status, "updatedAt") VALUES ('tenant-1', 'tenant@handlers.test', 'TENANT', 'APPROVED', $1)`, now)
	exec(`INSERT INTO public."Apartment" (id, number, "homeownersAssociationId", "userId", email, "externalApartmentId", "externalOwnerId", "shareNumerator", "shareDenominator", "updatedAt")
		VALUES ('apt-1', '1', 'h1', 'tenant-1', 'tenant@handlers.test', 'apt-1', 'apt-1', 1, 2, $1)`, now)
	exec(`INSERT INTO public."Apartment" (id, number, "homeownersAssociationId", "userId", email, "externalApartmentId", "externalOwnerId", "shareNumerator", "shareDenominator", "updatedAt")
		VALUES ('apt-2', '2', 'h1', NULL, 'other@handlers.test', 'apt-2', 'apt-2', 1, 2, $1)`, now)

	service := &usecase.Service{
		Votings:  votingstore.NewVotings(db),
		Accounts: accountAccess{users: userstore.NewUsers(db)},
		Mail:     email.NewService(email.Config{}, zap.NewNop()),
		Logger:   logging.New,
	}
	router := httpx.NewRouter(authAdmin{}, adminChecker{admin: true}, zap.NewNop())
	for _, mw := range middleware {
		router.Use(mw)
	}
	httpapi.Register(router, httpapi.Deps{Service: service})
	return router
}

type authAdmin struct{}

func (authAdmin) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: "admin-1"}, true
}

func callAdmin(t *testing.T, handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func TestVotingAdminHandlersLifecycle(t *testing.T) {
	server := setupAdminVotingHandlers(t)

	created := callAdmin(t, server, http.MethodPost, "/api/admin/votings",
		`{"hoaId":"h1","title":"Budżet 2027","questions":[{"text":"Czy budżet?"}]}`)
	require.Equal(t, http.StatusOK, created.Code, "create: %d %s", created.Code, created.Body.String())
	var createdBody struct {
		ID string `json:"id"`
	}
	err := json.Unmarshal(created.Body.Bytes(), &createdBody)
	require.NoError(t, err, "create body = %s (%v)", created.Body.String(), err)
	require.NotEmpty(t, createdBody.ID, "create body = %s (%v)", created.Body.String(), err)
	id := createdBody.ID

	steps := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/api/admin/votings", "", 200},
		{http.MethodGet, "/api/admin/votings?status=DRAFT", "", 200},
		{http.MethodGet, "/api/admin/votings/" + id, "", 200},
		{http.MethodGet, "/api/admin/votings/missing", "", 404},
		{http.MethodPut, "/api/admin/votings/" + id, `{"hoaId":"h1","title":"Budżet poprawiony","questions":[{"text":"Czy budżet?"}]}`, 200},
		{http.MethodPost, "/api/admin/votings/" + id + "/status", `{"status":"ACTIVE"}`, 200},
		{http.MethodPost, "/api/admin/votings/" + id + "/status", `{"status":"DRAFT"}`, 400},
		{http.MethodPost, "/api/admin/votings/" + id + "/notify", `{"userIds":["tenant-1"]}`, 200},
		{http.MethodPost, "/api/admin/votings/" + id + "/meeting-ballots", `{"apartmentId":"apt-2","answers":{"q1":"FOR"}}`, 0},
		{http.MethodGet, "/api/admin/votings/" + id + "/apartments", "", 200},
		{http.MethodDelete, "/api/admin/votings/" + id + "/meeting-ballots/apt-2", "", 0},
		{http.MethodDelete, "/api/admin/votings/" + id, "", 400},
	}
	for _, step := range steps {
		rec := callAdmin(t, server, step.method, step.path, step.body)
		assert.False(t, step.want != 0 && rec.Code != step.want, "%s %s: status %d, want %d (body %s)", step.method, step.path, rec.Code, step.want, rec.Body.String())
		assert.False(t, step.want == 0 && rec.Code >= 500, "%s %s: status %d body %s", step.method, step.path, rec.Code, rec.Body.String())
	}

	// A draft can be deleted; a second draft exercises the delete path.
	second := callAdmin(t, server, http.MethodPost, "/api/admin/votings",
		`{"hoaId":"h1","title":"Do usunięcia","questions":[{"text":"Pytanie?"}]}`)
	var secondBody struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(second.Body.Bytes(), &secondBody)
	rec := callAdmin(t, server, http.MethodDelete, "/api/admin/votings/"+secondBody.ID, "")
	assert.Equal(t, http.StatusOK, rec.Code, "delete draft: %d %s", rec.Code, rec.Body.String())
}

// The notification reads the voting and sends e-mails; it writes nothing, so
// the route is read-only and it must not make the admin's client read from
// the writer.
func TestNotificationDoesNotRenewTheStickyCookie(t *testing.T) {
	t.Parallel()
	server := setupAdminVotingHandlersWith(t, httpx.StickyWriter([]byte("test-key"), time.Minute, false))

	created := callAdmin(t, server, http.MethodPost, "/api/admin/votings",
		`{"hoaId":"h1","title":"Powiadomienie","questions":[{"text":"Czy budżet?"}]}`)
	require.Equal(t, http.StatusOK, created.Code, "create: %d %s", created.Code, created.Body.String())
	var body struct {
		ID string `json:"id"`
	}
	require.NoError(t, json.Unmarshal(created.Body.Bytes(), &body), "create body %s", created.Body.String())
	require.NotEmpty(t, body.ID, "create body %s", created.Body.String())

	activated := callAdmin(t, server, http.MethodPost, "/api/admin/votings/"+body.ID+"/status", `{"status":"ACTIVE"}`)
	require.Equal(t, http.StatusOK, activated.Code, "activate: %d %s", activated.Code, activated.Body.String())

	notified := callAdmin(t, server, http.MethodPost, "/api/admin/votings/"+body.ID+"/notify", `{"userIds":["tenant-1"]}`)
	require.Equal(t, http.StatusOK, notified.Code, "notify: %d %s", notified.Code, notified.Body.String())
	assert.Empty(t, notified.Header().Get("Set-Cookie"), "notify set a cookie: %q", notified.Header().Get("Set-Cookie"))
}

func TestVotingAdminMalformedBodies(t *testing.T) {
	server := setupAdminVotingHandlers(t)

	// A non-object JSON body reads as no fields: the status change is
	// refused by the use case, never a 500.
	rec := callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", `["ACTIVE"]`)
	assert.Less(t, rec.Code, 500, "array status body: %d %s", rec.Code, rec.Body.String())
	// An empty body behaves the same.
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", "")
	assert.Less(t, rec.Code, 500, "empty status body: %d %s", rec.Code, rec.Body.String())
	// Meeting ballot without answers is refused by parsing.
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/meeting-ballots", `{"apartmentId":"apt-1"}`)
	assert.Less(t, rec.Code, 500, "answerless meeting ballot: %d %s", rec.Code, rec.Body.String())
	// Oversized bodies are refused by the transport.
	big := `{"status":"` + strings.Repeat("x", 1<<20) + `"}`
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", big)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, "oversized status body: %d, want 413", rec.Code)
	// The apartments picker of a missing voting is a 404.
	rec = callAdmin(t, server, http.MethodGet, "/api/admin/votings/missing/apartments", "")
	assert.Equal(t, http.StatusNotFound, rec.Code, "missing apartments: %d %s, want 404", rec.Code, rec.Body.String())
}

func TestVotingAdminOversizedAndMalformedFields(t *testing.T) {
	server := setupAdminVotingHandlers(t)

	// Oversized bodies are refused by the fields reader before any flow.
	big := `{"hoaId":"h1","title":"` + strings.Repeat("x", 1<<20) + `","questions":[{"text":"Czy?"}]}`
	rec := callAdmin(t, server, http.MethodPost, "/api/admin/votings", big)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, "oversized create: %d %s, want 413", rec.Code, rec.Body.String())
	rec = callAdmin(t, server, http.MethodPut, "/api/admin/votings/v1", big)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, "oversized update: %d %s, want 413", rec.Code, rec.Body.String())

	// A non-array userIds reads as no recipients, never a 500.
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/notify", `{"userIds":"tenant-1"}`)
	assert.Less(t, rec.Code, 500, "string userIds: %d %s", rec.Code, rec.Body.String())
}
