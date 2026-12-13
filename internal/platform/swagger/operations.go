package swagger

import (
	"net/http"
	"strings"

	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// addOperation describes one route: its summary, tag and security, the
// request structures (path parameters, query, body) and every response it
// can answer with.
func addOperation(reflector *openapi31.Reflector, route httpx.Route, schema httpx.RouteSchema, tag string) error {
	oc, err := reflector.NewOperationContext(route.Method, openAPIPath(route.Path))
	if err != nil {
		return err
	}
	if schema.OperationID != "" {
		oc.SetID(schema.OperationID)
	}
	oc.SetSummary(schema.Summary)
	oc.SetDescription(schema.Description)
	oc.SetTags(tag)
	if route.Policy != "Public" {
		oc.AddSecurity(sessionScheme)
	}
	for _, structure := range []any{schema.Params, schema.Query, schema.Request} {
		if structure != nil {
			oc.AddReqStructure(structure)
		}
	}
	addResponses(oc, route, schema)
	oc.(openapi31.OperationExposer).Operation().WithMapOfAnythingItem("x-error-codes", effectiveErrorCodes(route, schema))
	return reflector.AddOperation(oc)
}

// addResponses documents the success answer and one error answer per
// status the operation's error codes produce.
func addResponses(oc openapi.OperationContext, route httpx.Route, schema httpx.RouteSchema) {
	status := schema.SuccessStatus
	if status == 0 {
		status = http.StatusOK
	}
	var body any
	if status < http.StatusMultipleChoices {
		body = schema.Response
	}
	oc.AddRespStructure(body, openapi.WithHTTPStatus(status))

	statuses := map[int]bool{}
	for _, code := range effectiveErrorCodes(route, schema) {
		for _, errorStatus := range codeStatuses[code] {
			statuses[errorStatus] = true
		}
	}
	if schema.Request != nil {
		statuses[http.StatusRequestEntityTooLarge] = true
	}
	for errorStatus := range statuses {
		oc.AddRespStructure(Error{}, openapi.WithHTTPStatus(errorStatus), withDescription(statusDescriptions[errorStatus]))
	}
}

func withDescription(text string) openapi.ContentOption {
	return func(cu *openapi.ContentUnit) {
		cu.Description = text
	}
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
