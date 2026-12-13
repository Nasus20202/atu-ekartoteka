// Package swagger serves the OpenAPI documentation of the API on staging
// and in development (ENABLE_SWAGGER=true). The document is built by
// swaggest/openapi-go from the router's own route registry, so it cannot
// drift from the routes the server actually serves: every path, method and
// access policy is derived from the same registration the router enforces.
package swagger

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
	"github.com/swaggest/jsonschema-go"
	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// Paths of the documentation itself.
const (
	DocPath = "/swagger/doc.json"
	UIPath  = "/swagger/index.html"
)

// sessionScheme is the name of the cookie security scheme every
// non-public operation requires.
const sessionScheme = "session"

const infoDescription = "The JSON API of eKartoteka, served by the Go server.\n\n" +
	"**Authentication** is the session cookie (`ekartoteka_session`, or " +
	"`__Host-ekartoteka_session` on HTTPS) set at sign-in; sign in through the web UI " +
	"first and this page sends the cookie with every request. Public operations carry " +
	"no security requirement; User operations need a signed-in account, Admin " +
	"operations an approved administrator.\n\n" +
	"**CSRF**: unsafe (non-GET) requests from a browser origin other than the app's " +
	"own are refused (403, code `forbidden`) by the cross-origin check; there is no " +
	"token.\n\n" +
	"**Read-your-writes**: after a successful mutation the client reads from the " +
	"writer for a short window, so lists reflect writes immediately even while a " +
	"read replica lags.\n\n" +
	"Every error answer uses the shared `Error` schema with a stable `code`. " +
	"Full documentation lives in `docs/` of the repository. " +
	"This documentation is served only when ENABLE_SWAGGER=true (development and staging)."

// Register adds the documentation routes to the router, behind the Admin
// policy: only a signed-in administrator sees them. The spec is built from
// the routes registered so far, so call Register after every domain has
// registered (the app wires it last).
func Register(router *httpx.Router, version string) {
	spec := BuildSpec(router.Routes(), router.Schemas(), version)
	ui := httpSwagger.Handler(httpSwagger.URL(DocPath))
	router.Get(httpx.Admin, "/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusTemporaryRedirect, "/swagger/index.html")
	})
	// One catch-all route serves both the spec and the UI: Gin rejects a
	// static sibling of a wildcard segment-tree.
	router.Get(httpx.Admin, "/swagger/*rest", func(c *gin.Context) {
		if c.Request.URL.Path == DocPath {
			c.Data(http.StatusOK, "application/json", spec)
			return
		}
		ui.ServeHTTP(c.Writer, c.Request)
	})
}

// BuildSpec renders the OpenAPI 3.1 document of the registered API routes.
// A registration the generator cannot describe is a programming error, so
// it panics; the app's spec tests exercise every registration.
func BuildSpec(routes []httpx.Route, schemas map[string]httpx.RouteSchema, version string) []byte {
	reflector := newReflector(version)
	used := map[string]bool{}
	for _, route := range routes {
		if !documented(route) {
			continue
		}
		schema := schemas[route.Method+" "+route.Path]
		tag := tagFor(route.Path)
		used[tag] = true
		if err := addOperation(reflector, route, schema, tag); err != nil {
			panic("swagger: " + route.Method + " " + route.Path + ": " + err.Error())
		}
	}
	reflector.SpecEns().WithTags(areaTags(used)...)
	data, err := json.MarshalIndent(reflector.Spec, "", "  ")
	if err != nil {
		panic("swagger: " + err.Error())
	}
	return data
}

// documented reports whether a route belongs to the API document: the
// /api/ routes, not the documentation itself.
func documented(route httpx.Route) bool {
	return strings.HasPrefix(route.Path, "/api/") && !strings.HasPrefix(route.Path, "/swagger")
}

// newReflector returns the OpenAPI 3.1 reflector with the document header,
// the cookie security scheme and the schema rules of this API.
func newReflector(version string) *openapi31.Reflector {
	reflector := openapi31.NewReflector()
	description := infoDescription
	reflector.SpecEns().WithInfo(openapi31.Info{Title: "eKartoteka API", Version: version, Description: &description})
	reflector.SpecEns().WithServers(openapi31.Server{URL: "/"})
	reflector.SpecEns().SetAPIKeySecurity(sessionScheme, "ekartoteka_session", openapi.InCookie,
		"The eKartoteka session cookie set at sign-in.")
	reflector.AddTypeMapping(decimal.Decimal{}, "")
	reflector.AddTypeMapping(isotime.Time{}, time.Time{})
	// The only raw JSON fields of the API are profile fields that must be
	// JSON strings, so they are documented as strings.
	reflector.AddTypeMapping(json.RawMessage{}, "")
	for t := range httpx.EnumTypes {
		reflector.InlineDefinition(reflect.Zero(t).Interface())
	}
	reflector.DefaultOptions = append(reflector.DefaultOptions,
		jsonschema.InterceptDefName(componentName()),
		jsonschema.InterceptSchema(enumSchemas),
		jsonschema.InterceptProp(amountPatterns),
		jsonschema.InterceptNullability(collectionsAreNotNullable),
	)
	return reflector
}
