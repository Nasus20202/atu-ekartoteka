package httpx_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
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
		assert.Equal(t, c.status, response.Code, "%s: %d %s", c.name, response.Code, response.Body.String())
		assert.JSONEq(t, c.body, response.Body.String(), "%s: %d %s", c.name, response.Code, response.Body.String())
		assert.False(t, response.Code != 200 && !strings.HasPrefix(response.Header().Get("Content-Type"), "application/json"), "%s: content type %q", c.name, response.Header().Get("Content-Type"))
	}

	admins.calls = nil
	call(router, "GET", "/api/admin", "-")
	assert.Equal(t, 0, len(admins.calls), "anonymous requests must be rejected without a database lookup")
	call(router, "GET", "/api/admin", "user-id")
	assert.Equal(t, []string{"user-id"}, admins.calls, "the role is always resolved from the database: %v", admins.calls)
}

func TestAdminAttemptLog(t *testing.T) {
	capture := logtest.Start(t)
	router, _, _ := newRouter()
	router.Get(httpx.Admin.Attempt("attempt"), "/api/logged", ok)
	router.Get(httpx.Admin, "/api/silent", ok)

	call(router, "GET", "/api/silent", "-")
	call(router, "GET", "/api/silent", "tenant-id")
	call(router, "GET", "/api/logged", "admin-id")
	require.Equal(t, 0, len(capture.Entries(t)), "nothing is logged without an attempt or for an admin: %s", capture.String())

	call(router, "GET", "/api/logged", "-")
	call(router, "GET", "/api/logged", "tenant-id")
	entries := capture.Find(t, "attempt")
	require.Equal(t, 2, len(entries), "entries: %s", capture.String())
	_, has := entries[0]["user_id"]
	assert.False(t, has, "anonymous attempt: %v", entries[0])
	assert.Equal(t, "warn", entries[0]["level"], "anonymous attempt: %v", entries[0])
	assert.Equal(t, "auth.admin-guard", entries[0]["logger"], "anonymous attempt: %v", entries[0])
	assert.Equal(t, "tenant-id", entries[1]["user_id"], "rejected user attempt: %v", entries[1])
}

func TestRegistrationRequiresAPolicy(t *testing.T) {
	router, _, _ := newRouter()
	for name, register := range map[string]func(){
		"zero policy":    func() { router.Get(httpx.Policy{}, "/api/x", ok) },
		"missing method": func() { router.Handle(httpx.Public, "", "/api/x", ok) },
	} {
		func() {
			defer func() {
				assert.NotNil(t, recover(), "%s: registration must panic", name)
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
	got := router.Routes()
	assert.Equal(t, want, got, "routes: %+v", got)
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

	got := call(router, "HEAD", "/api/health", "-").Code
	assert.Equal(t, 200, got, "HEAD on a GET route: %d", got)
	got2 := call(router, "POST", "/api/health", "-")
	assert.Equal(t, 405, got2.Code, "another method on a known path: %d %q Allow=%q", got2.Code, got2.Body.String(), got2.Header().Get("Allow"))
	assert.Equal(t, 0, got2.Body.Len(), "another method on a known path: %d %q Allow=%q", got2.Code, got2.Body.String(), got2.Header().Get("Allow"))
	assert.Equal(t, "GET, HEAD", got2.Header().Get("Allow"), "another method on a known path: %d %q Allow=%q", got2.Code, got2.Body.String(), got2.Header().Get("Allow"))
	got22 := call(router, "GET", "/api/health/abc", "-").Header().Get("Allow")
	assert.Equal(t, "POST", got22, "Allow of a POST-only path: %q", got22)
	router.Post(httpx.Public, "/register", ok)
	got = call(router, "GET", "/register", "-").Code
	assert.Equal(t, http.StatusTeapot, got, "a page path with a POST route stays a page: %d", got)
	got222 := call(router, "POST", "/api/health/abc", "-").Body.String()
	assert.Equal(t, `"abc"`, got222, "path value: %s", got222)
	got = call(router, "GET", "/api/nope", "-").Code
	assert.Equal(t, http.StatusTeapot, got, "unknown path goes to the fallback: %d", got)
	assert.Equal(t, []string{"outer", "inner"}, order[:2], "middleware order: %v", order)
	assert.Equal(t, 0, auth.calls, "public routes must not decode the session: %d", auth.calls)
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
			require.Equal(t, c.status, recorder.Code, "status = %d, want %d", recorder.Code, c.status)
			contentType := recorder.Header().Get("Content-Type")
			assert.True(t, strings.HasPrefix(contentType, "application/json"), "Content-Type = %q", contentType)
			var got map[string]any
			err := json.Unmarshal(recorder.Body.Bytes(), &got)
			require.NoError(t, err, "body %q is not a JSON object: %v", recorder.Body.String(), err)
			assert.Equal(t, c.body, got, "body = %v, want %v", got, c.body)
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
	require.False(t, httpx.BindJSON(c, &dst), "invalid body must be refused")
	require.Equal(t, 422, recorder.Code, "status = %d, want 422 (body %s)", recorder.Code, recorder.Body.String())
	body := recorder.Body.String()
	assert.True(t, strings.Contains(body, `"fields":`), "body = %s, want JSON-named fields for email and age", body)
	assert.True(t, strings.Contains(body, `"email":"email"`), "body = %s, want JSON-named fields for email and age", body)
	assert.True(t, strings.Contains(body, `"age":"min"`), "body = %s, want JSON-named fields for email and age", body)

	c, _ = testContext(`{"email":"a@example.pl","age":30}`)
	assert.True(t, httpx.BindJSON(c, &dst), "valid body: %+v", dst)
	assert.Equal(t, "a@example.pl", dst.Email, "valid body: %+v", dst)
	assert.Equal(t, 30, dst.Age, "valid body: %+v", dst)

	c, recorder = testContext(`{"email":3,"age":30}`)
	assert.False(t, httpx.BindJSON(c, &dst), "type error: ok/status = %d, want refused 422", recorder.Code)
	assert.Equal(t, 422, recorder.Code, "type error: ok/status = %d, want refused 422", recorder.Code)

	c, recorder = testContext(`{`)
	assert.False(t, httpx.BindJSON(c, &dst), "malformed: status = %d, want 400", recorder.Code)
	assert.Equal(t, 400, recorder.Code, "malformed: status = %d, want 400", recorder.Code)
}

func TestSessionHelpers(t *testing.T) {
	_, signedIn := httpx.Session(context.Background())
	assert.False(t, signedIn, "a bare context has no session")
	identity, signedIn := httpx.Session(httpx.WithIdentity(context.Background(), httpx.Identity{UserID: "u", MustChangePassword: true}))
	assert.True(t, signedIn, "WithIdentity: %+v %v", identity, signedIn)
	assert.Equal(t, "u", identity.UserID, "WithIdentity: %+v %v", identity, signedIn)
	assert.True(t, identity.MustChangePassword, "WithIdentity: %+v %v", identity, signedIn)
	_, signedIn = (httpx.AnonymousAuthenticator{}).Authenticate(nil)
	assert.False(t, signedIn, "the stand-in authenticator signs nobody in")
	allowed, _ := (httpx.DenyAdminChecker{}).HasAdminAccess(context.Background(), "x")
	assert.False(t, allowed, "the stand-in admin checker allows nobody")
}

func TestErrorCodesAreStable(t *testing.T) {
	want := []string{
		"invalid", "not-found", "failed", "unauthenticated",
		"forbidden", "password-change-required", "invalid-credentials", "validation",
	}
	require.Equal(t, len(want), len(httpx.ErrorCodes), "codes = %v, want %v", httpx.ErrorCodes, want)
	for i, code := range want {
		assert.Equal(t, code, httpx.ErrorCodes[i], "code %d = %q, want %q", i, httpx.ErrorCodes[i], code)
	}
}
