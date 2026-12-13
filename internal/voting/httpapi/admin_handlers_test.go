package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"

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
	fresh := dbtest.New(t)
	db := fresh.Open(t)
	ctx := context.Background()
	now := time.Now().UTC()
	exec := func(sql string, args ...any) {
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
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
	if created.Code != http.StatusOK {
		t.Fatalf("create: %d %s", created.Code, created.Body.String())
	}
	var createdBody struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &createdBody); err != nil || createdBody.ID == "" {
		t.Fatalf("create body = %s (%v)", created.Body.String(), err)
	}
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
		if step.want != 0 && rec.Code != step.want {
			t.Errorf("%s %s: status %d, want %d (body %s)", step.method, step.path, rec.Code, step.want, rec.Body.String())
		}
		if step.want == 0 && rec.Code >= 500 {
			t.Errorf("%s %s: status %d body %s", step.method, step.path, rec.Code, rec.Body.String())
		}
	}

	// A draft can be deleted; a second draft exercises the delete path.
	second := callAdmin(t, server, http.MethodPost, "/api/admin/votings",
		`{"hoaId":"h1","title":"Do usunięcia","questions":[{"text":"Pytanie?"}]}`)
	var secondBody struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(second.Body.Bytes(), &secondBody)
	if rec := callAdmin(t, server, http.MethodDelete, "/api/admin/votings/"+secondBody.ID, ""); rec.Code != http.StatusOK {
		t.Errorf("delete draft: %d %s", rec.Code, rec.Body.String())
	}
}

func TestVotingAdminMalformedBodies(t *testing.T) {
	server := setupAdminVotingHandlers(t)

	// A non-object JSON body reads as no fields: the status change is
	// refused by the use case, never a 500.
	rec := callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", `["ACTIVE"]`)
	if rec.Code >= 500 {
		t.Errorf("array status body: %d %s", rec.Code, rec.Body.String())
	}
	// An empty body behaves the same.
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", "")
	if rec.Code >= 500 {
		t.Errorf("empty status body: %d %s", rec.Code, rec.Body.String())
	}
	// Meeting ballot without answers is refused by parsing.
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/meeting-ballots", `{"apartmentId":"apt-1"}`)
	if rec.Code >= 500 {
		t.Errorf("answerless meeting ballot: %d %s", rec.Code, rec.Body.String())
	}
	// Oversized bodies are refused by the transport.
	big := `{"status":"` + strings.Repeat("x", 1<<20) + `"}`
	rec = callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/status", big)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized status body: %d, want 413", rec.Code)
	}
	// The apartments picker of a missing voting is a 404.
	rec = callAdmin(t, server, http.MethodGet, "/api/admin/votings/missing/apartments", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("missing apartments: %d %s, want 404", rec.Code, rec.Body.String())
	}
}

func TestVotingAdminOversizedAndMalformedFields(t *testing.T) {
	server := setupAdminVotingHandlers(t)

	// Oversized bodies are refused by the fields reader before any flow.
	big := `{"hoaId":"h1","title":"` + strings.Repeat("x", 1<<20) + `","questions":[{"text":"Czy?"}]}`
	if rec := callAdmin(t, server, http.MethodPost, "/api/admin/votings", big); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized create: %d %s, want 413", rec.Code, rec.Body.String())
	}
	if rec := callAdmin(t, server, http.MethodPut, "/api/admin/votings/v1", big); rec.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized update: %d %s, want 413", rec.Code, rec.Body.String())
	}

	// A non-array userIds reads as no recipients, never a 500.
	if rec := callAdmin(t, server, http.MethodPost, "/api/admin/votings/v1/notify", `{"userIds":"tenant-1"}`); rec.Code >= 500 {
		t.Errorf("string userIds: %d %s", rec.Code, rec.Body.String())
	}
}
