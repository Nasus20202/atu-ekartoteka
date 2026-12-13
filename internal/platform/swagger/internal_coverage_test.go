package swagger

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func TestTagForEveryArea(t *testing.T) {
	cases := map[string]string{
		"/api/auth/login":                  "Auth",
		"/api/account":                     "Account",
		"/api/admin/import/validate":       "Admin: import",
		"/api/admin/hoa":                   "Admin: HOAs",
		"/api/admin/apartments":            "Admin: apartments",
		"/api/admin/unassigned-apartments": "Admin: apartments",
		"/api/admin/users":                 "Admin: users",
		"/api/admin/settings":              "Admin: settings",
		"/api/admin/votings":               "Voting",
		"/api/votings":                     "Voting",
		"/api/settlements":                 "Settlements",
		"/api/charges":                     "Tenant data",
		"/api/payments":                    "Tenant data",
		"/api/dashboard/user":              "Tenant data",
		"/api/health/liveness":             "Health",
		"/api/admin/stats":                 "System",
		"/api/version":                     "System",
		"/other":                           "System",
	}
	for path, want := range cases {
		name, description := tagFor(path)
		if name != want || description == "" {
			t.Errorf("tagFor(%q) = %q %q, want %q", path, name, description, want)
		}
	}
}

type queryProbe struct {
	Page     int     `json:"page" query:"page"`
	Search   string  `json:"search,omitempty" query:"q"`
	FromJSON string  `json:"fromJson"`
	Hidden   string  `json:"-"`
	Secret   string  `json:"secret"`
	Pointer  *string `json:"pointer"`
	EmbedProbe
}

type EmbedProbe struct {
	Since string `json:"since"`
}

func TestQueryParameters(t *testing.T) {
	generator := newSchemaGenerator()
	params := queryParameters(generator, reflect.TypeOf(queryProbe{}))
	byName := map[string]map[string]any{}
	for _, raw := range params {
		param := raw.(map[string]any)
		byName[param["name"].(string)] = param
	}
	for _, want := range []string{"page", "q", "fromJson", "secret", "pointer"} {
		if _, ok := byName[want]; !ok {
			t.Errorf("missing parameter %q in %v", want, byName)
		}
	}
	if _, ok := byName["embedProbe"]; !ok {
		t.Errorf("embedded struct field must appear as a $ref parameter: %v", byName)
	}
	// An unexported field (only reachable via a synthetic type) is skipped.
	synthetic := reflect.StructOf([]reflect.StructField{
		{Name: "Visible", Type: reflect.TypeOf(""), Tag: `json:"visible"`},
		{Name: "hidden", Type: reflect.TypeOf(""), PkgPath: "example.com/x"},
	})
	syntheticParams := queryParameters(generator, synthetic)
	if len(syntheticParams) != 1 {
		t.Errorf("synthetic params = %v, want only the visible field", syntheticParams)
	}
	if byName["page"]["required"] != true {
		t.Errorf("page required = %v", byName["page"]["required"])
	}
	if byName["q"]["required"] != false {
		t.Errorf("omitempty q required = %v", byName["q"]["required"])
	}
	if byName["pointer"]["required"] != false {
		t.Errorf("pointer required = %v", byName["pointer"]["required"])
	}
	// Pointer-to-struct and non-struct inputs are tolerated.
	if got := queryParameters(generator, reflect.TypeOf(&queryProbe{})); len(got) == 0 {
		t.Error("pointer to struct must still yield parameters")
	}
	if got := queryParameters(generator, reflect.TypeOf(42)); got != nil {
		t.Errorf("int query type = %v, want nil", got)
	}
	if got := queryParameters(generator, nil); got != nil {
		t.Errorf("nil query type = %v, want nil", got)
	}
}

func TestOperationSummaryAndDescription(t *testing.T) {
	route := httpx.Route{Method: http.MethodPost, Path: "/api/auth/login", Policy: "Public"}
	if got := operationSummary(route, httpx.RouteSchema{Summary: "Zaloguj się"}, true); got != "Zaloguj się" {
		t.Errorf("registered summary = %q", got)
	}
	if got := operationSummary(route, httpx.RouteSchema{}, false); got != "POST auth login" {
		t.Errorf("fallback summary = %q", got)
	}
	if got := operationDescription(route, httpx.RouteSchema{Description: "Opis operacji."}); got != "Opis operacji." {
		t.Errorf("description = %q", got)
	}
	if got := operationDescription(route, httpx.RouteSchema{}); got == "" {
		t.Error("policy description must be non-empty")
	}
	if got := httpStatusKey(418); got != "418" {
		t.Errorf("status key = %q", got)
	}
}

type swaggerAdminAuth struct{}

func (swaggerAdminAuth) Authenticate(_ *http.Request) (httpx.Identity, bool) {
	return httpx.Identity{UserID: "admin-1"}, true
}

type swaggerAdminChecker struct{}

func (swaggerAdminChecker) HasAdminAccess(context.Context, string) (bool, error) { return true, nil }

func TestRegisterRedirectAndDocWithAdmin(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := httpx.NewRouter(swaggerAdminAuth{}, swaggerAdminChecker{}, zap.NewNop())
	router.Get(httpx.Public, "/api/health/liveness", func(c *gin.Context) { c.Status(http.StatusOK) })
	Register(router, "test")

	redirect := httptest.NewRecorder()
	router.ServeHTTP(redirect, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	if redirect.Code != http.StatusTemporaryRedirect || redirect.Header().Get("Location") != UIPath {
		t.Errorf("redirect = %d %q", redirect.Code, redirect.Header().Get("Location"))
	}

	doc := httptest.NewRecorder()
	router.ServeHTTP(doc, httptest.NewRequest(http.MethodGet, DocPath, nil))
	if doc.Code != http.StatusOK {
		t.Fatalf("doc.json = %d %s", doc.Code, doc.Body.String())
	}
	if spec := decodeSpec(t, doc.Body.Bytes()); spec["info"] == nil {
		t.Errorf("spec = %v", spec)
	}

	ui := httptest.NewRecorder()
	router.ServeHTTP(ui, httptest.NewRequest(http.MethodGet, "/swagger/index.html", nil))
	if ui.Code >= 400 {
		t.Errorf("UI = %d", ui.Code)
	}
}
