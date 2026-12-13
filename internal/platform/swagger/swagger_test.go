package swagger

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type recordPath struct {
	ID string `path:"id" description:"The record id." example:"abc" required:"true"`
}

type recordBody struct {
	_     struct{}        `description:"A record that the test saves."`
	Name  string          `json:"name" description:"Display name of the record." example:"Lipowa 5/1" required:"true"`
	Price decimal.Decimal `json:"price" description:"Amount in PLN, as a decimal string." example:"10.50" required:"true"`
	Tags  []string        `json:"tags" description:"Labels of the record, never null." required:"true"`
}

type spec struct {
	OpenAPI    string                               `json:"openapi"`
	Info       map[string]any                       `json:"info"`
	Paths      map[string]map[string]map[string]any `json:"paths"`
	Components struct {
		Schemas         map[string]map[string]any `json:"schemas"`
		SecuritySchemes map[string]map[string]any `json:"securitySchemes"`
	} `json:"components"`
	Tags []map[string]any `json:"tags"`
}

func buildTestSpec(t *testing.T, routes []httpx.Route, schemas map[string]httpx.RouteSchema) spec {
	t.Helper()
	var doc spec
	if err := json.Unmarshal(BuildSpec(routes, schemas, "test"), &doc); err != nil {
		t.Fatalf("spec is not JSON: %v", err)
	}
	return doc
}

func TestBuildSpecDocumentsAPIRoutes(t *testing.T) {
	routes := []httpx.Route{
		{Method: http.MethodGet, Path: "/api/health", Policy: "Public"},
		{Method: http.MethodPost, Path: "/api/records/:id", Policy: "User"},
		{Method: http.MethodGet, Path: "/swagger/*rest", Policy: "Admin"},
	}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/records/:id": {
			Params:        recordPath{},
			Request:       recordBody{},
			Response:      recordBody{},
			OperationID:   "saveRecord",
			Summary:       "Save a record",
			Description:   "Saves the record. Requires a signed-in account.",
			ErrorCodes:    []string{httpx.CodeNotFound},
			SuccessStatus: http.StatusOK,
		},
	}
	doc := buildTestSpec(t, routes, schemas)

	if doc.OpenAPI != "3.1.0" {
		t.Errorf("openapi = %q, want 3.1.0", doc.OpenAPI)
	}
	if doc.Info["version"] != "test" {
		t.Errorf("info.version = %v, want test", doc.Info["version"])
	}
	if _, documented := doc.Paths["/swagger/{rest}"]; documented {
		t.Error("the documentation routes must not be part of the document")
	}
	health := doc.Paths["/api/health"]["get"]
	if health == nil {
		t.Fatal("GET /api/health is not documented")
	}
	if _, secured := health["security"]; secured {
		t.Error("a public operation must carry no security requirement")
	}
	save := doc.Paths["/api/records/{id}"]["post"]
	if save == nil {
		t.Fatal("POST /api/records/{id} is not documented; path parameters must use {} form")
	}
	if save["operationId"] != "saveRecord" || save["summary"] != "Save a record" {
		t.Errorf("operation metadata = %v / %v", save["operationId"], save["summary"])
	}
	if tags, _ := save["tags"].([]any); len(tags) != 1 || tags[0] != tagSystem {
		t.Errorf("tags = %v, want the System area tag", save["tags"])
	}
	security, _ := save["security"].([]any)
	if len(security) != 1 {
		t.Errorf("security = %v, want the session cookie scheme", save["security"])
	}
	if _, ok := doc.Components.SecuritySchemes[sessionScheme]; !ok {
		t.Error("the session cookie security scheme is missing")
	}
	if doc.Components.SecuritySchemes[sessionScheme]["in"] != "cookie" {
		t.Errorf("session scheme = %v, want a cookie", doc.Components.SecuritySchemes[sessionScheme])
	}
	if _, ok := doc.Components.Schemas["Error"]; !ok {
		t.Error("the shared Error schema is missing")
	}
	if _, ok := doc.Components.Schemas["RecordBody"]; !ok {
		t.Errorf("request/response schema is not a named component: %v", keys(doc.Components.Schemas))
	}
}

func TestBuildSpecMarksDecimalAmountsAndNonNullableCollections(t *testing.T) {
	routes := []httpx.Route{{Method: http.MethodPost, Path: "/api/records/:id", Policy: "User"}}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/records/:id": {Params: recordPath{}, Request: recordBody{}, Response: recordBody{}, ErrorCodes: []string{httpx.CodeInvalid}},
	}
	doc := buildTestSpec(t, routes, schemas)
	properties, _ := doc.Components.Schemas["RecordBody"]["properties"].(map[string]any)
	price, _ := properties["price"].(map[string]any)
	if price["pattern"] != decimalPattern {
		t.Errorf("price pattern = %v, want the decimal pattern", price["pattern"])
	}
	tags, _ := properties["tags"].(map[string]any)
	if tags["type"] != "array" {
		t.Errorf("tags type = %v, want a non-nullable array", tags["type"])
	}
	if name, _ := properties["name"].(map[string]any); name["description"] != "Display name of the record." {
		t.Errorf("name description = %v", name["description"])
	}
}

func TestBuildSpecPanicsOnUndescribableRoute(t *testing.T) {
	routes := []httpx.Route{{Method: "NOT A METHOD", Path: "/api/broken", Policy: "Public"}}
	defer func() {
		if recover() == nil {
			t.Fatal("BuildSpec must panic on a route it cannot describe")
		}
	}()
	BuildSpec(routes, map[string]httpx.RouteSchema{}, "test")
}

func TestDocumentedSelectsAPIRoutes(t *testing.T) {
	cases := map[string]bool{
		"/api/health":  true,
		"/api/":        true,
		"/swagger":     false,
		"/swagger/x":   false,
		"/login":       false,
		"/apiary/list": false,
	}
	for path, want := range cases {
		if got := documented(httpx.Route{Path: path}); got != want {
			t.Errorf("documented(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestOpenAPIPathUsesTemplateSyntax(t *testing.T) {
	cases := map[string]string{
		"/api/votings/:votingId":       "/api/votings/{votingId}",
		"/api/files/*rest":             "/api/files/{rest}",
		"/api/a/:x/b/:y":               "/api/a/{x}/b/{y}",
		"/api/health":                  "/api/health",
		"/api/admin/hoa/:hoaId/notice": "/api/admin/hoa/{hoaId}/notice",
	}
	for in, want := range cases {
		if got := openAPIPath(in); got != want {
			t.Errorf("openAPIPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for key := range m {
		out = append(out, key)
	}
	return out
}

func TestRegisterMountsDocumentationBehindAdmin(t *testing.T) {
	router := httpx.NewRouter(nil, nil, zap.NewNop())
	Register(router, "test")
	var found []httpx.Route
	for _, route := range router.Routes() {
		if route.Path == "/swagger" || route.Path == "/swagger/*rest" {
			found = append(found, route)
		}
	}
	if len(found) != 2 {
		t.Fatalf("Register mounted %d documentation routes, want 2", len(found))
	}
	for _, route := range found {
		if route.Policy != "Admin" {
			t.Errorf("%s policy = %s, want Admin", route.Path, route.Policy)
		}
	}
}
