package httpx_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// fakeAuth signs a request in as the user named by the X-Test-User header.
type fakeAuth struct{ calls int }

func (f *fakeAuth) Authenticate(r *http.Request) (httpx.Identity, bool) {
	f.calls++
	values, present := r.Header["X-Test-User"]
	if !present {
		return httpx.Identity{}, false
	}
	return httpx.Identity{UserID: values[0]}, true
}

type fakeAdmins struct {
	admins map[string]bool
	err    error
	calls  []string
}

func (f *fakeAdmins) HasAdminAccess(_ context.Context, userID string) (bool, error) {
	f.calls = append(f.calls, userID)
	return f.admins[userID], f.err
}

func newRouter() (*httpx.Router, *fakeAuth, *fakeAdmins) {
	auth := &fakeAuth{}
	admins := &fakeAdmins{admins: map[string]bool{"admin-id": true}}
	return httpx.NewRouter(auth, admins, logging.New("auth.admin-guard")), auth, admins
}

func call(handler http.Handler, method, path, user string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, nil)
	if user != "-" {
		request.Header.Set("X-Test-User", user)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func ok(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	c.JSON(http.StatusOK, map[string]string{"user": identity.UserID})
}

func TestPolicies(t *testing.T) {
	router, _, admins := newRouter()
	router.Get(httpx.Public, "/api/public", ok)
	router.Get(httpx.User, "/api/user", ok)
	router.Get(httpx.Admin, "/api/admin", ok)
	router.Post(httpx.User, "/api/action", ok)
	router.Post(httpx.Admin, "/api/admin-action", ok)

	cases := []struct {
		name, method, path, user string
		status                   int
		body                     string
	}{
		{"public, anonymous", "GET", "/api/public", "-", 200, `{"user":""}`},
		{"public, signed in", "GET", "/api/public", "user-1", 200, `{"user":"user-1"}`},
		{"user, signed in", "GET", "/api/user", "user-1", 200, `{"user":"user-1"}`},
		{"user, anonymous", "GET", "/api/user", "-", 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"user, session without a user id", "GET", "/api/user", "", 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"admin, admin", "GET", "/api/admin", "admin-id", 200, `{"user":"admin-id"}`},
		{"admin, tenant", "GET", "/api/admin", "tenant-id", 403, `{"code":"forbidden","message":"Forbidden"}`},
		{"admin, anonymous", "GET", "/api/admin", "-", 401, `{"code":"unauthenticated","message":"Forbidden"}`},
		{"action, anonymous", "POST", "/api/action", "-", 401, `{"code":"unauthenticated","message":"You must be signed in"}`},
		{"admin action, anonymous", "POST", "/api/admin-action", "-", 401, `{"code":"unauthenticated","message":"Forbidden"}`},
		{"admin action, tenant", "POST", "/api/admin-action", "tenant-id", 403, `{"code":"forbidden","message":"Forbidden"}`},
	}
	for _, c := range cases {
		response := call(router, c.method, c.path, c.user)
		if response.Code != c.status || !httpxtest.JSONEqual(response.Body.String(), c.body) {
			t.Errorf("%s: %d %s", c.name, response.Code, response.Body.String())
		}
		if response.Code != 200 && !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json") {
			t.Errorf("%s: content type %q", c.name, response.Header().Get("Content-Type"))
		}
	}

	admins.calls = nil
	call(router, "GET", "/api/admin", "-")
	if len(admins.calls) != 0 {
		t.Error("anonymous requests must be rejected without a database lookup")
	}
	call(router, "GET", "/api/admin", "user-id")
	if !reflect.DeepEqual(admins.calls, []string{"user-id"}) {
		t.Errorf("the role is always resolved from the database: %v", admins.calls)
	}
}

func TestAdminAttemptLog(t *testing.T) {
	capture := logtest.Start(t)
	router, _, _ := newRouter()
	router.Get(httpx.Admin.Attempt("attempt"), "/api/logged", ok)
	router.Get(httpx.Admin, "/api/silent", ok)

	call(router, "GET", "/api/silent", "-")
	call(router, "GET", "/api/silent", "tenant-id")
	call(router, "GET", "/api/logged", "admin-id")
	if len(capture.Entries(t)) != 0 {
		t.Fatalf("nothing is logged without an attempt or for an admin: %s", capture.String())
	}

	call(router, "GET", "/api/logged", "-")
	call(router, "GET", "/api/logged", "tenant-id")
	entries := capture.Find(t, "attempt")
	if len(entries) != 2 {
		t.Fatalf("entries: %s", capture.String())
	}
	if _, has := entries[0]["user_id"]; has || entries[0]["level"] != "warn" || entries[0]["logger"] != "auth.admin-guard" {
		t.Errorf("anonymous attempt: %v", entries[0])
	}
	if entries[1]["user_id"] != "tenant-id" {
		t.Errorf("rejected user attempt: %v", entries[1])
	}
}

func TestRegistrationRequiresAPolicy(t *testing.T) {
	router, _, _ := newRouter()
	for name, register := range map[string]func(){
		"zero policy":    func() { router.Get(httpx.Policy{}, "/api/x", ok) },
		"missing method": func() { router.Handle(httpx.Public, "", "/api/x", ok) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: registration must panic", name)
				}
			}()
			register()
		}()
	}
}

func TestRoutesListing(t *testing.T) {
	router, _, _ := newRouter()
	router.Get(httpx.Public, "/api/health", ok)
	router.Post(httpx.Admin.Attempt("Unauthorized import attempt"), "/api/admin/import", ok)
	router.Delete(httpx.User, "/api/things/:id", ok)

	want := []httpx.Route{
		{Method: "GET", Path: "/api/health", Policy: "Public"},
		{Method: "POST", Path: "/api/admin/import", Policy: "Admin", Attempt: "Unauthorized import attempt"},
		{Method: "DELETE", Path: "/api/things/:id", Policy: "User"},
	}
	if got := router.Routes(); !reflect.DeepEqual(got, want) {
		t.Errorf("routes: %+v", got)
	}
}

func TestDispatch(t *testing.T) {
	router, auth, _ := newRouter()
	order := []string{}
	for _, name := range []string{"outer", "inner"} {
		router.Use(func(c *gin.Context) {
			order = append(order, name)
			c.Next()
		})
	}
	router.Fallback(func(c *gin.Context) { c.Writer.WriteHeader(http.StatusTeapot) })
	router.Get(httpx.Public, "/api/health", func(c *gin.Context) { c.Writer.WriteHeader(http.StatusOK) })
	router.Post(httpx.Public, "/api/health/:name", func(c *gin.Context) {
		c.JSON(200, c.Param("name"))
	})

	if got := call(router, "HEAD", "/api/health", "-").Code; got != 200 {
		t.Errorf("HEAD on a GET route: %d", got)
	}
	if got := call(router, "POST", "/api/health", "-"); got.Code != 405 || got.Body.Len() != 0 || got.Header().Get("Allow") != "GET, HEAD" {
		t.Errorf("another method on a known path: %d %q Allow=%q", got.Code, got.Body.String(), got.Header().Get("Allow"))
	}
	if got := call(router, "GET", "/api/health/abc", "-").Header().Get("Allow"); got != "POST" {
		t.Errorf("Allow of a POST-only path: %q", got)
	}
	router.Post(httpx.Public, "/register", ok)
	if got := call(router, "GET", "/register", "-").Code; got != http.StatusTeapot {
		t.Errorf("a page path with a POST route stays a page: %d", got)
	}
	if got := call(router, "POST", "/api/health/abc", "-").Body.String(); got != `"abc"` {
		t.Errorf("path value: %s", got)
	}
	if got := call(router, "GET", "/api/nope", "-").Code; got != http.StatusTeapot {
		t.Errorf("unknown path goes to the fallback: %d", got)
	}
	if !reflect.DeepEqual(order[:2], []string{"outer", "inner"}) {
		t.Errorf("middleware order: %v", order)
	}
	if auth.calls != 0 {
		t.Errorf("public routes must not decode the session: %d", auth.calls)
	}
}

func TestWriteResult(t *testing.T) {
	type data struct {
		ID string `json:"id"`
	}
	cases := []struct {
		name   string
		result usecase.Result[data]
		status int
		body   map[string]any
	}{
		{"success", usecase.Ok(data{ID: "a<b"}), 200, map[string]any{"id": "a<b"}},
		{"invalid", usecase.Invalid[data]("Nieprawidłowe dane"), 400, map[string]any{"code": "invalid", "message": "Nieprawidłowe dane"}},
		{"not found", usecase.NotFound[data]("Not found"), 404, map[string]any{"code": "not-found", "message": "Not found"}},
		{"failed", usecase.Failed[data]("Błąd"), 500, map[string]any{"code": "failed", "message": "Błąd"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			httpx.WriteResult(ctx, c.result)
			if recorder.Code != c.status {
				t.Fatalf("status = %d, want %d", recorder.Code, c.status)
			}
			if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "application/json") {
				t.Errorf("Content-Type = %q", got)
			}
			var got map[string]any
			if err := json.Unmarshal(recorder.Body.Bytes(), &got); err != nil {
				t.Fatalf("body %q is not a JSON object: %v", recorder.Body.String(), err)
			}
			if !reflect.DeepEqual(got, c.body) {
				t.Errorf("body = %v, want %v", got, c.body)
			}
		})
	}
}

func testContext(body string) (*gin.Context, *httptest.ResponseRecorder) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest("POST", "/", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, recorder
}

func TestBindJSON(t *testing.T) {
	var dst struct {
		Email string `json:"email" binding:"required,email"`
		Age   int    `json:"age" binding:"min=18"`
	}
	c, recorder := testContext(`{"email":"nope","age":3}`)
	if httpx.BindJSON(c, &dst) {
		t.Fatal("invalid body must be refused")
	}
	if recorder.Code != 422 {
		t.Fatalf("status = %d, want 422 (body %s)", recorder.Code, recorder.Body.String())
	}
	if body := recorder.Body.String(); !strings.Contains(body, `"fields":`) || !strings.Contains(body, `"email":"email"`) || !strings.Contains(body, `"age":"min"`) {
		t.Errorf("body = %s, want JSON-named fields for email and age", body)
	}

	c, _ = testContext(`{"email":"a@example.pl","age":30}`)
	if !httpx.BindJSON(c, &dst) || dst.Email != "a@example.pl" || dst.Age != 30 {
		t.Errorf("valid body: %+v", dst)
	}

	c, recorder = testContext(`{"email":3,"age":30}`)
	if httpx.BindJSON(c, &dst) || recorder.Code != 422 {
		t.Errorf("type error: ok/status = %d, want refused 422", recorder.Code)
	}

	c, recorder = testContext(`{`)
	if httpx.BindJSON(c, &dst) || recorder.Code != 400 {
		t.Errorf("malformed: status = %d, want 400", recorder.Code)
	}
}

func TestSessionHelpers(t *testing.T) {
	if _, signedIn := httpx.Session(context.Background()); signedIn {
		t.Error("a bare context has no session")
	}
	identity, signedIn := httpx.Session(httpx.WithIdentity(context.Background(), httpx.Identity{UserID: "u", MustChangePassword: true}))
	if !signedIn || identity.UserID != "u" || !identity.MustChangePassword {
		t.Errorf("WithIdentity: %+v %v", identity, signedIn)
	}
	if _, signedIn := (httpx.AnonymousAuthenticator{}).Authenticate(nil); signedIn {
		t.Error("the stand-in authenticator signs nobody in")
	}
	if allowed, _ := (httpx.DenyAdminChecker{}).HasAdminAccess(context.Background(), "x"); allowed {
		t.Error("the stand-in admin checker allows nobody")
	}
}

func TestErrorCodesAreStable(t *testing.T) {
	want := []string{
		"invalid", "not-found", "failed", "unauthenticated",
		"forbidden", "password-change-required", "invalid-credentials", "validation",
	}
	if len(httpx.ErrorCodes) != len(want) {
		t.Fatalf("codes = %v, want %v", httpx.ErrorCodes, want)
	}
	for i, code := range want {
		if httpx.ErrorCodes[i] != code {
			t.Errorf("code %d = %q, want %q", i, httpx.ErrorCodes[i], code)
		}
	}
}
