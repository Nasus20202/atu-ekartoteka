package swagger

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func operationSummary(route httpx.Route, schema httpx.RouteSchema, registered bool) string {
	if registered && schema.Summary != "" {
		return schema.Summary
	}
	return summaryFor(route.Method, route.Path)
}

func operationDescription(route httpx.Route, schema httpx.RouteSchema) string {
	text := schema.Description
	if text == "" {
		text = policyDescription(route.Policy)
	}
	return text
}

func successResponses(generator *schemaGenerator, route httpx.Route, schema httpx.RouteSchema, registered bool) map[string]any {
	responses := map[string]any{}
	status := schema.SuccessStatus
	if status == 0 {
		status = http.StatusOK
	}
	success := map[string]any{"description": http.StatusText(status)}
	if registered && schema.Response != nil && status < 300 {
		success["content"] = jsonContent(generator.schemaFor(reflect.TypeOf(schema.Response)))
	} else if status < 300 && !registered {
		success["content"] = jsonContent(map[string]any{"type": "object"})
	}
	responses[httpStatusKey(status)] = success

	for _, code := range effectiveErrorCodes(route, schema) {
		for _, errorStatus := range codeStatuses[code] {
			responses[httpStatusKey(errorStatus)] = errorResponse(statusDescriptions[errorStatus])
		}
	}
	if registered && schema.Request != nil {
		responses["413"] = errorResponse(statusDescriptions[http.StatusRequestEntityTooLarge])
	}
	return responses
}

func httpStatusKey(status int) string {
	return strings.TrimSpace(strings.Repeat("", 0)) + intToString(status)
}

func intToString(status int) string {
	return fmt.Sprintf("%d", status)
}

// queryParameters reflects a query struct into OpenAPI parameters: names
// come from the `query` tag, else the json tag; descriptions and examples
// from the `doc` and `example` tags.
func queryParameters(generator *schemaGenerator, t reflect.Type) []any {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == nil || t.Kind() != reflect.Struct {
		return nil
	}
	var parameters []any
	for i := range t.NumField() {
		field := t.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue
		}
		name := field.Tag.Get("query")
		if name == "" {
			name, _ = parseJSONTag(field.Tag.Get("json"), field.Name)
		} else {
			name, _, _ = strings.Cut(name, ",")
		}
		if name == "" || name == "-" {
			continue
		}
		parameter := map[string]any{
			"name":        name,
			"in":          "query",
			"required":    !strings.Contains(field.Tag.Get("json"), "omitempty") && field.Type.Kind() != reflect.Pointer,
			"description": fieldDescription(field, "", name),
			"schema":      generator.schemaFor(field.Type),
		}
		if example := fieldExample(field, parameter["schema"].(map[string]any), "", name); example != nil {
			parameter["example"] = example
		}
		parameters = append(parameters, parameter)
	}
	return parameters
}
