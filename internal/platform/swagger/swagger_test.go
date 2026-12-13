package swagger

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	err := json.Unmarshal(BuildSpec(routes, schemas, "test"), &doc)
	require.NoError(t, err, "spec is not JSON: %v", err)
	return doc
}

func TestBuildSpecDocumentsAPIRoutes(t *testing.T) {
	t.Parallel()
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

	assert.Equal(t, "3.1.0", doc.OpenAPI, "openapi = %q, want 3.1.0", doc.OpenAPI)
	assert.Equal(t, "test", doc.Info["version"], "info.version = %v, want test", doc.Info["version"])
	_, documented := doc.Paths["/swagger/{rest}"]
	assert.False(t, documented, "the documentation routes must not be part of the document")
	health := doc.Paths["/api/health"]["get"]
	require.NotNil(t, health, "GET /api/health is not documented")
	_, secured := health["security"]
	assert.False(t, secured, "a public operation must carry no security requirement")
	save := doc.Paths["/api/records/{id}"]["post"]
	require.NotNil(t, save, "POST /api/records/{id} is not documented; path parameters must use {} form")
	assert.Equal(t, "saveRecord", save["operationId"], "operation metadata = %v / %v", save["operationId"], save["summary"])
	assert.Equal(t, "Save a record", save["summary"], "operation metadata = %v / %v", save["operationId"], save["summary"])
	tags, _ := save["tags"].([]any)
	assert.Equal(t, 1, len(tags), "tags = %v, want the System area tag", save["tags"])
	assert.Equal(t, tagSystem, tags[0], "tags = %v, want the System area tag", save["tags"])
	security, _ := save["security"].([]any)
	assert.Equal(t, 1, len(security), "security = %v, want the session cookie scheme", save["security"])
	_, ok := doc.Components.SecuritySchemes[sessionScheme]
	assert.True(t, ok, "the session cookie security scheme is missing")
	assert.Equal(t, "cookie", doc.Components.SecuritySchemes[sessionScheme]["in"], "session scheme = %v, want a cookie", doc.Components.SecuritySchemes[sessionScheme])
	_, ok = doc.Components.Schemas["Error"]
	assert.True(t, ok, "the shared Error schema is missing")
	_, ok = doc.Components.Schemas["RecordBody"]
	assert.True(t, ok, "request/response schema is not a named component: %v", keys(doc.Components.Schemas))
}

func TestBuildSpecMarksDecimalAmountsAndNonNullableCollections(t *testing.T) {
	t.Parallel()
	routes := []httpx.Route{{Method: http.MethodPost, Path: "/api/records/:id", Policy: "User"}}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/records/:id": {Params: recordPath{}, Request: recordBody{}, Response: recordBody{}, ErrorCodes: []string{httpx.CodeInvalid}},
	}
	doc := buildTestSpec(t, routes, schemas)
	properties, _ := doc.Components.Schemas["RecordBody"]["properties"].(map[string]any)
	price, _ := properties["price"].(map[string]any)
	assert.Equal(t, decimalPattern, price["pattern"], "price pattern = %v, want the decimal pattern", price["pattern"])
	tags, _ := properties["tags"].(map[string]any)
	assert.Equal(t, "array", tags["type"], "tags type = %v, want a non-nullable array", tags["type"])
	name, _ := properties["name"].(map[string]any)
	assert.Equal(t, "Display name of the record.", name["description"], "name description = %v", name["description"])
}

func TestBuildSpecPanicsOnUndescribableRoute(t *testing.T) {
	t.Parallel()
	routes := []httpx.Route{{Method: "NOT A METHOD", Path: "/api/broken", Policy: "Public"}}
	defer func() {
		require.NotNil(t, recover(), "BuildSpec must panic on a route it cannot describe")
	}()
	BuildSpec(routes, map[string]httpx.RouteSchema{}, "test")
}

func TestDocumentedSelectsAPIRoutes(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"/api/health":  true,
		"/api/":        true,
		"/swagger":     false,
		"/swagger/x":   false,
		"/login":       false,
		"/apiary/list": false,
	}
	for path, want := range cases {
		got := documented(httpx.Route{Path: path})
		assert.Equal(t, want, got, "documented(%q) = %v, want %v", path, got, want)
	}
}

func TestOpenAPIPathUsesTemplateSyntax(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"/api/votings/:votingId":       "/api/votings/{votingId}",
		"/api/files/*rest":             "/api/files/{rest}",
		"/api/a/:x/b/:y":               "/api/a/{x}/b/{y}",
		"/api/health":                  "/api/health",
		"/api/admin/hoa/:hoaId/notice": "/api/admin/hoa/{hoaId}/notice",
	}
	for in, want := range cases {
		got := openAPIPath(in)
		assert.Equal(t, want, got, "openAPIPath(%q) = %q, want %q", in, got, want)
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
	t.Parallel()
	router := httpx.NewRouter(nil, nil, zap.NewNop())
	Register(router, "test")
	var found []httpx.Route
	for _, route := range router.Routes() {
		if route.Path == "/swagger" || route.Path == "/swagger/*rest" {
			found = append(found, route)
		}
	}
	require.Equal(t, 2, len(found), "Register mounted %d documentation routes, want 2", len(found))
	for _, route := range found {
		assert.Equal(t, "Admin", route.Policy, "%s policy = %s, want Admin", route.Path, route.Policy)
	}
}
