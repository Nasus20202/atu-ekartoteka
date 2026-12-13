package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/users/httpapi"
	usersstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	"github.com/nasus20202/atu-ekartoteka/internal/users/usecase"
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

type fakeMailer struct{ approved, activation []string }

func (f *fakeMailer) SendAccountApproved(_ context.Context, to, _ string) email.Result {
	f.approved = append(f.approved, to)
	return email.Result{OK: true}
}

func (f *fakeMailer) SendAccountActivation(_ context.Context, to, _, _ string) email.Result {
	f.activation = append(f.activation, to)
	return email.Result{OK: true}
}

type env struct {
	router *httpx.Router
	mail   *fakeMailer
	users  *usersstore.Users
}

func newEnv(t *testing.T) *env {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
	}
	exec(`INSERT INTO "User" (id, email, role, status, "updatedAt")
		VALUES ('admin-1', 'admin@example.com', 'ADMIN', 'APPROVED', now()),
		       ('tenant-1', 'tenant@example.com', 'TENANT', 'PENDING', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('h1', 'h1', 'HOA', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, email, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $1, $2, 'Owner', 'h1', $3, true, $1, $1, now())`
	exec(apartment, "apt-1", "tenant@example.com", nil)
	exec(apartment, "apt-2", "new@example.com", nil)

	mail := &fakeMailer{}
	service := &usecase.Service{
		Users: usersstore.NewUsers(db), Apartments: apartmentsstore.NewApartments(db),
		Mail: mail, Logger: logging.New, Now: time.Now,
	}
	router := httpx.NewRouter(fakeAuth{}, fakeAdmins{}, logging.New("test"))
	httpapi.Register(router, httpapi.Deps{Service: service})
	return &env{router: router, mail: mail, users: usersstore.NewUsers(db)}
}

func (e *env) call(t *testing.T, method, path, user, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != "" {
		reader = strings.NewReader(body)
	} else {
		reader = strings.NewReader("")
	}
	request := httptest.NewRequest(method, path, reader)
	if user != "" {
		request.Header.Set("X-Test-User", user)
	}
	recorder := httptest.NewRecorder()
	e.router.ServeHTTP(recorder, request)
	return recorder
}

func decodeBody[T any](t *testing.T, recorder *httptest.ResponseRecorder) T {
	t.Helper()
	var out T
	err := json.Unmarshal(recorder.Body.Bytes(), &out)
	require.NoError(t, err, "body %q does not decode: %v", recorder.Body.String(), err)
	return out
}

func TestAdminUserEndpoints(t *testing.T) {
	e := newEnv(t)

	rec := e.call(t, "GET", "/api/admin/users", "tenant-1", "")
	assert.Equal(t, http.StatusForbidden, rec.Code, "tenant list: %d %s, want 403", rec.Code, rec.Body.String())
	rec = e.call(t, "GET", "/api/admin/users", "", "")
	assert.Equal(t, http.StatusUnauthorized, rec.Code, "anonymous list: %d, want 401", rec.Code)

	// The list route keeps its old bare error body.
	rec = e.call(t, "GET", "/api/admin/users?role=BOSS", "admin-1", "")
	assert.Equal(t, http.StatusBadRequest, rec.Code, "bad role: %d %s", rec.Code, rec.Body.String())
	assert.Equal(t, `{"code":"invalid","message":"Invalid role"}`, rec.Body.String(), "bad role: %d %s", rec.Code, rec.Body.String())

	rec = e.call(t, "GET", "/api/admin/users?status=PENDING", "admin-1", "")
	require.Equal(t, http.StatusOK, rec.Code, "list: %d %s", rec.Code, rec.Body.String())
	var list struct {
		Users []struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"users"`
		Pagination struct {
			Total int64 `json:"total"`
		} `json:"pagination"`
	}
	err := json.Unmarshal(rec.Body.Bytes(), &list)
	require.NoError(t, err, "list body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, int64(1), list.Pagination.Total, "list body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, 1, len(list.Users), "list body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, "tenant-1", list.Users[0].ID, "list body: %s err=%v", rec.Body.String(), err)

	// Create answers with the CreatedUser shape.
	rec = e.call(t, "POST", "/api/admin/users", "admin-1",
		`{"email":"Made@Example.com","password":"password123","name":"Made"}`)
	require.Equal(t, http.StatusOK, rec.Code, "create: %d %s", rec.Code, rec.Body.String())
	created := decodeBody[map[string]any](t, rec)
	assert.Equal(t, "made@example.com", created["email"], "created = %v", created)
	assert.Equal(t, "TENANT", created["role"], "created = %v", created)
	assert.Equal(t, "PENDING", created["status"], "created = %v", created)
	_, present := created["mustChangePassword"]
	assert.False(t, present, "created = %v, want no mustChangePassword field", created)
	stored, err := e.users.FindByEmail(context.Background(), "made@example.com")
	require.NoError(t, err, "stored: %+v err=%v, want mustChangePassword", stored, err)
	require.NotNil(t, stored, "stored: %+v err=%v, want mustChangePassword", stored, err)
	require.True(t, stored.MustChangePassword, "stored: %+v err=%v, want mustChangePassword", stored, err)

	rec = e.call(t, "POST", "/api/admin/users", "admin-1",
		`{"email":"made@example.com","password":"password123"}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "duplicate: %d %s, want 400 invalid", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), `"code":"invalid"`), "duplicate: %d %s, want 400 invalid", rec.Code, rec.Body.String())

	// Approving with an apartment assigns it and mails the tenant once.
	rec = e.call(t, "PATCH", "/api/admin/users", "admin-1",
		`{"userId":"tenant-1","status":"APPROVED","apartmentIds":["apt-1"]}`)
	require.Equal(t, http.StatusOK, rec.Code, "approve: %d %s", rec.Code, rec.Body.String())
	var approved struct {
		User struct {
			Status     string `json:"status"`
			Apartments []struct {
				ID string `json:"id"`
			} `json:"apartments"`
		} `json:"user"`
	}
	err = json.Unmarshal(rec.Body.Bytes(), &approved)
	require.NoError(t, err, "approve body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, "APPROVED", approved.User.Status, "approve body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, 1, len(approved.User.Apartments), "approve body: %s err=%v", rec.Body.String(), err)
	require.Equal(t, "apt-1", approved.User.Apartments[0].ID, "approve body: %s err=%v", rec.Body.String(), err)
	assert.Equal(t, 1, len(e.mail.approved), "approval mail = %v", e.mail.approved)
	assert.Equal(t, "tenant@example.com", e.mail.approved[0], "approval mail = %v", e.mail.approved)

	// The same apartment for the made user is occupied now.
	rec = e.call(t, "PATCH", "/api/admin/users", "admin-1",
		`{"userId":"`+stored.ID+`","status":"APPROVED","apartmentIds":["apt-1"]}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "occupied: %d %s", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), "already assigned"), "occupied: %d %s", rec.Code, rec.Body.String())

	// Bulk create over the free apartment, then an empty selection is refused.
	rec = e.call(t, "POST", "/api/admin/users/bulk-create", "admin-1", `{"apartmentIds":["apt-2"]}`)
	assert.Equal(t, http.StatusOK, rec.Code, "bulk create: %d %s", rec.Code, rec.Body.String())
	assert.Equal(t, `{"created":1,"skipped":0,"errors":0,"emailFailed":0}`, rec.Body.String(), "bulk create: %d %s", rec.Code, rec.Body.String())
	assert.Equal(t, 1, len(e.mail.activation), "activation mail = %v", e.mail.activation)
	assert.Equal(t, "new@example.com", e.mail.activation[0], "activation mail = %v", e.mail.activation)
	rec = e.call(t, "POST", "/api/admin/users/bulk-assign", "admin-1", `{"apartmentIds":[]}`)
	assert.Equal(t, http.StatusBadRequest, rec.Code, "empty bulk assign: %d %s", rec.Code, rec.Body.String())
	assert.True(t, strings.Contains(rec.Body.String(), "Select at least one apartment"), "empty bulk assign: %d %s", rec.Code, rec.Body.String())
}

func TestAdminUserMalformedBodies(t *testing.T) {
	e := newEnv(t)

	cases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodPost, "/api/admin/users", `{`, http.StatusBadRequest},
		{http.MethodPatch, "/api/admin/users", `{`, http.StatusBadRequest},
		{http.MethodPost, "/api/admin/users/bulk-create", `{`, http.StatusBadRequest},
		{http.MethodPost, "/api/admin/users/bulk-assign", `{"apartmentIds":42}`, http.StatusBadRequest},
		{http.MethodPost, "/api/admin/users/bulk-create", `{"apartmentIds":"apt-1"}`, http.StatusBadRequest},
		{http.MethodPost, "/api/admin/users", `{"email":42,"password":"password123"}`, http.StatusBadRequest},
		{http.MethodPost, "/api/admin/users", `{"email":"x@example.com","password":42}`, http.StatusBadRequest},
	}
	for _, tc := range cases {
		rec := e.call(t, tc.method, tc.path, "admin-1", tc.body)
		assert.Equal(t, tc.want, rec.Code, "%s %s %s: %d %s, want %d", tc.method, tc.path, tc.body, rec.Code, rec.Body.String(), tc.want)
	}
}
