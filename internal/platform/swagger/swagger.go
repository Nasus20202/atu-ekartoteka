// Package swagger serves the OpenAPI documentation of the API on staging
// and in development (ENABLE_SWAGGER=true). The spec is generated from the
// router's own route registry, so it cannot drift from the routes the
// server actually serves: every path, method and access policy is derived
// from the same registration the router enforces.
package swagger

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Paths of the documentation itself.
const (
	DocPath = "/swagger/doc.json"
	UIPath  = "/swagger/index.html"
)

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

// summaryFor turns "POST /api/admin/import/settlements/preview" into a
// readable operation summary.
func summaryFor(method, path string) string {
	parts := []string{}
	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if segment == "" || segment == "api" {
			continue
		}
		if strings.HasPrefix(segment, ":") || strings.HasPrefix(segment, "*") {
			continue
		}
		parts = append(parts, segment)
	}
	return method + " " + strings.Join(parts, " ")
}

func paramNames(path string) []string {
	names := []string{}
	for _, segment := range strings.Split(path, "/") {
		if strings.HasPrefix(segment, ":") || strings.HasPrefix(segment, "*") {
			names = append(names, segment[1:])
		}
	}
	return names
}

// openAPIPath converts a Gin path ("/api/votings/:votingId") to the OpenAPI
// template form ("/api/votings/{votingId}").
func openAPIPath(path string) string {
	parts := strings.Split(path, "/")
	for index, part := range parts {
		if strings.HasPrefix(part, ":") || strings.HasPrefix(part, "*") {
			parts[index] = "{" + part[1:] + "}"
		}
	}
	return strings.Join(parts, "/")
}

func jsonContent(schema map[string]any) map[string]any {
	return map[string]any{"application/json": map[string]any{"schema": schema}}
}

// BuildSpec renders the OpenAPI document from the registered routes and
// their typed schemas (see httpx.Router.RegisterSchema).
func BuildSpec(routes []httpx.Route, schemas map[string]httpx.RouteSchema, version string) []byte {
	generator := newSchemaGenerator()
	generator.components["Error"] = errorComponent()
	generator.components["Pagination"] = paginationComponent()
	paths := map[string]any{}
	tagDescriptions := map[string]string{}
	for _, route := range routes {
		if strings.HasPrefix(route.Path, "/swagger") || !strings.HasPrefix(route.Path, "/api/") {
			continue
		}
		tag, tagDescription := tagFor(route.Path)
		if _, seen := tagDescriptions[tag]; !seen {
			tagDescriptions[tag] = tagDescription
		}
		schema, registered := schemas[route.Method+" "+route.Path]
		responses := successResponses(generator, route, schema, registered)
		operation := map[string]any{
			"tags":        []string{tag},
			"summary":     operationSummary(route, schema, registered),
			"description": operationDescription(route, schema),
			"responses":   responses,
		}
		if registered && schema.OperationID != "" {
			operation["operationId"] = schema.OperationID
		}
		if codes := effectiveErrorCodes(route, schema); len(codes) > 0 {
			operation["x-error-codes"] = stringsToAny(codes)
		}
		var parameters []any
		for _, name := range paramNames(route.Path) {
			parameter := map[string]any{
				"name": name, "in": "path", "required": true,
				"schema": map[string]any{"type": "string"},
			}
			if doc, ok := schema.PathParams[name]; ok {
				parameter["description"] = doc.Description
				ss := parameter["schema"].(map[string]any)
				if doc.Format != "" {
					ss["format"] = doc.Format
				}
				if doc.Example != "" {
					ss["example"] = doc.Example
				}
				if doc.Minimum != nil {
					ss["minimum"] = *doc.Minimum
				}
				if doc.Maximum != nil {
					ss["maximum"] = *doc.Maximum
				}
			}
			parameters = append(parameters, parameter)
		}
		if registered && schema.Query != nil {
			parameters = append(parameters, queryParameters(generator, reflect.TypeOf(schema.Query))...)
		}
		if len(parameters) > 0 {
			operation["parameters"] = parameters
		}
		if registered && schema.Request != nil {
			operation["requestBody"] = map[string]any{
				"required": true,
				"content":  jsonContent(generator.schemaFor(reflect.TypeOf(schema.Request))),
			}
		} else if !registered && (route.Method == http.MethodPost || route.Method == http.MethodPut || route.Method == http.MethodPatch) {
			operation["requestBody"] = map[string]any{
				"required": false,
				"content":  jsonContent(map[string]any{"type": "object"}),
			}
		}
		if route.Policy != "Public" {
			operation["security"] = []any{map[string]any{"session": []string{}}}
		}
		path := openAPIPath(route.Path)
		item, _ := paths[path].(map[string]any)
		if item == nil {
			item = map[string]any{}
			paths[path] = item
		}
		item[strings.ToLower(route.Method)] = operation
	}
	tags := make([]any, 0, len(tagDescriptions))
	for _, name := range tagOrder {
		if description, ok := tagDescriptions[name]; ok {
			tags = append(tags, map[string]any{"name": name, "description": description})
		}
	}
	generator.finish()
	spec := map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":   "eKartoteka API",
			"version": version,
			"description": "The JSON API of eKartoteka, served by the Go server.\n\n" +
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
				"This documentation is served only when ENABLE_SWAGGER=true (development and staging).",
		},
		"servers": []any{map[string]any{"url": "/"}},
		"tags":    tags,
		"paths":   paths,
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"session": map[string]any{
					"type":        "apiKey",
					"in":          "cookie",
					"name":        "ekartoteka_session",
					"description": "The eKartoteka session cookie set at sign-in.",
				},
			},
			"schemas": generator.components,
		},
	}
	data, _ := json.MarshalIndent(spec, "", "  ")
	return data
}
