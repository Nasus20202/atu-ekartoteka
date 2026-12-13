package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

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
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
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
	if err := json.Unmarshal(recorder.Body.Bytes(), &out); err != nil {
		t.Fatalf("body %q does not decode: %v", recorder.Body.String(), err)
	}
	return out
}

func TestAdminUserEndpoints(t *testing.T) {
	e := newEnv(t)

	if rec := e.call(t, "GET", "/api/admin/users", "tenant-1", ""); rec.Code != http.StatusForbidden {
		t.Errorf("tenant list: %d %s, want 403", rec.Code, rec.Body.String())
	}
	if rec := e.call(t, "GET", "/api/admin/users", "", ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous list: %d, want 401", rec.Code)
	}

	// The list route keeps its old bare error body.
	rec := e.call(t, "GET", "/api/admin/users?role=BOSS", "admin-1", "")
	if rec.Code != http.StatusBadRequest || rec.Body.String() != `{"code":"invalid","message":"Invalid role"}` {
		t.Errorf("bad role: %d %s", rec.Code, rec.Body.String())
	}

	rec = e.call(t, "GET", "/api/admin/users?status=PENDING", "admin-1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("list: %d %s", rec.Code, rec.Body.String())
	}
	var list struct {
		Users []struct {
			ID   string `json:"id"`
			Role string `json:"role"`
		} `json:"users"`
		Pagination struct {
			Total int64 `json:"total"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil || list.Pagination.Total != 1 ||
		len(list.Users) != 1 || list.Users[0].ID != "tenant-1" {
		t.Fatalf("list body: %s err=%v", rec.Body.String(), err)
	}

	// Create answers with the old action's CreatedUser shape.
	rec = e.call(t, "POST", "/api/admin/users", "admin-1",
		`{"email":"Made@Example.com","password":"password123","name":"Made"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	created := decodeBody[map[string]any](t, rec)
	if created["email"] != "made@example.com" || created["role"] != "TENANT" || created["status"] != "PENDING" {
		t.Errorf("created = %v", created)
	}
	if _, present := created["mustChangePassword"]; present {
		t.Errorf("created = %v, want the old select without mustChangePassword", created)
	}
	stored, err := e.users.FindByEmail(context.Background(), "made@example.com")
	if err != nil || stored == nil || !stored.MustChangePassword {
		t.Fatalf("stored: %+v err=%v, want mustChangePassword", stored, err)
	}

	rec = e.call(t, "POST", "/api/admin/users", "admin-1",
		`{"email":"made@example.com","password":"password123"}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), `"code":"invalid"`) {
		t.Errorf("duplicate: %d %s, want 400 invalid", rec.Code, rec.Body.String())
	}

	// Approving with an apartment assigns it and mails the tenant once.
	rec = e.call(t, "PATCH", "/api/admin/users", "admin-1",
		`{"userId":"tenant-1","status":"APPROVED","apartmentIds":["apt-1"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", rec.Code, rec.Body.String())
	}
	var approved struct {
		User struct {
			Status     string `json:"status"`
			Apartments []struct {
				ID string `json:"id"`
			} `json:"apartments"`
		} `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &approved); err != nil || approved.User.Status != "APPROVED" ||
		len(approved.User.Apartments) != 1 || approved.User.Apartments[0].ID != "apt-1" {
		t.Fatalf("approve body: %s err=%v", rec.Body.String(), err)
	}
	if len(e.mail.approved) != 1 || e.mail.approved[0] != "tenant@example.com" {
		t.Errorf("approval mail = %v", e.mail.approved)
	}

	// The same apartment for the made user is occupied now.
	rec = e.call(t, "PATCH", "/api/admin/users", "admin-1",
		`{"userId":"`+stored.ID+`","status":"APPROVED","apartmentIds":["apt-1"]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "already assigned") {
		t.Errorf("occupied: %d %s", rec.Code, rec.Body.String())
	}

	// Bulk create over the free apartment, then an empty selection is refused.
	rec = e.call(t, "POST", "/api/admin/users/bulk-create", "admin-1", `{"apartmentIds":["apt-2"]}`)
	if rec.Code != http.StatusOK || rec.Body.String() != `{"created":1,"skipped":0,"errors":0,"emailFailed":0}` {
		t.Errorf("bulk create: %d %s", rec.Code, rec.Body.String())
	}
	if len(e.mail.activation) != 1 || e.mail.activation[0] != "new@example.com" {
		t.Errorf("activation mail = %v", e.mail.activation)
	}
	rec = e.call(t, "POST", "/api/admin/users/bulk-assign", "admin-1", `{"apartmentIds":[]}`)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Select at least one apartment") {
		t.Errorf("empty bulk assign: %d %s", rec.Code, rec.Body.String())
	}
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
		if rec.Code != tc.want {
			t.Errorf("%s %s %s: %d %s, want %d", tc.method, tc.path, tc.body, rec.Code, rec.Body.String(), tc.want)
		}
	}
}
