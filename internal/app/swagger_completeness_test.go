package app

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// The documented spec must be complete: every operation summarized,
// described and typed, or the test names what is missing.
func TestOpenAPISpecIsComplete(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	err := PrintOpenAPI(context.Background(), config.FromEnv(func(string) string { return "" }), &buf)
	require.NoError(t, err)
	var spec map[string]any
	err = json.Unmarshal(buf.Bytes(), &spec)
	require.NoError(t, err)
	paths, _ := spec["paths"].(map[string]any)
	require.NotEmpty(t, paths, "no paths in spec")
	bodyless := map[string]bool{
		"POST /api/auth/session":         true,
		"POST /api/auth/logout":          true,
		"POST /api/account/verification": true,
		"POST /api/account/totp/setup":   true,
		// OTLP protobuf, not JSON
		"POST /api/telemetry/traces": true,
		"POST /api/telemetry/logs":   true,
	}
	seenIDs := map[string]string{}
	for path, rawItem := range paths {
		assert.True(t, strings.HasPrefix(path, "/api/"), "documented path outside /api/: %s", path)
		item, _ := rawItem.(map[string]any)
		for method, rawOp := range item {
			op, _ := rawOp.(map[string]any)
			where := strings.ToUpper(method) + " " + path
			checkOperation(t, where, method, path, op, bodyless)
			if id, _ := op["operationId"].(string); id != "" {
				other, dup := seenIDs[id]
				assert.False(t, dup, "%s: operationId %q also used by %s", where, id, other)
				seenIDs[id] = where
			}
		}
	}
	checkNoPlaceholders(t, spec, "$")
	components, _ := spec["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	checkPropertiesDescribed(t, schemas)
	checkSchemaNames(t, schemas)
	checkExamples(t, schemas)
	checkExamplesValidate(t, buf.Bytes(), schemas)
	errorSchema, _ := schemas["Error"].(map[string]any)
	require.NotNil(t, errorSchema, "no Error component schema")
	codes := enumValues(errorSchema)
	for _, want := range httpx.ErrorCodes {
		found := false
		for _, code := range codes {
			if code == want {
				found = true
			}
		}
		assert.True(t, found, "Error.code enum misses %q", want)
	}
}

func checkOperation(t *testing.T, where, method, path string, op map[string]any, bodyless map[string]bool) {
	t.Helper()
	summary, _ := op["summary"].(string)
	assert.NotEmpty(t, summary, "%s: missing summary", where)
	assert.NotEqual(t, derivedSummary(method, path), summary, "%s: summary is derived from the path (%q)", where, summary)
	id, _ := op["operationId"].(string)
	assert.NotEmpty(t, id, "%s: missing operationId", where)
	description, _ := op["description"].(string)
	assert.NotEmpty(t, description, "%s: missing description", where)
	if description != "" {
		sentences := countSentences(description)
		assert.GreaterOrEqual(t, sentences, 2, "%s: description has %d sentence(s), want at least 2: %q", where, sentences, description)
		for _, fragment := range []string{"Admin. ", "User. ", "Public. "} {
			assert.False(t, strings.HasPrefix(description, fragment), "%s: description starts with the policy fragment %q; write prose", where, fragment)
		}
	}
	checkErrorConsistency(t, where, op)
	responses, _ := op["responses"].(map[string]any)
	success := findSuccess(responses)
	assert.NotNil(t, success, "%s: no 2xx response", where)
	if success != nil {
		schema := responseSchema(success)
		assert.False(t, schema == nil && !isNoContent(success), "%s: 2xx response without a schema", where)
	}
	for _, code := range []string{"500"} {
		assert.NotNil(t, responses[code], "%s: missing %s error response", where, code)
	}
	for code, raw := range responses {
		if code >= "400" {
			schema := responseSchema(raw.(map[string]any))
			assert.True(t, isErrorRef(schema), "%s: response %s does not reference the Error schema: %v", where, code, schema)
		}
	}
	isMutation := map[string]bool{"post": true, "put": true, "patch": true}[method]
	if isMutation && !bodyless[where] {
		body, _ := op["requestBody"].(map[string]any)
		content, _ := body["content"].(map[string]any)
		jsonBody, _ := content["application/json"].(map[string]any)
		assert.NotNil(t, jsonBody, "%s: mutation without a request body schema", where)
		assert.NotNil(t, jsonBody["schema"], "%s: mutation without a request body schema", where)
	}
	if params, _ := op["parameters"].([]any); params != nil {
		for _, raw := range params {
			param, _ := raw.(map[string]any)
			assert.NotNil(t, param["description"], "%s: parameter %v without a description", where, param["name"])
			assert.NotEmpty(t, param["description"], "%s: parameter %v without a description", where, param["name"])
			schema, _ := param["schema"].(map[string]any)
			if schema == nil {
				assert.Fail(t, fmt.Sprintf("%s: parameter %v without a typed schema", where, param["name"]))
			} else {
				assert.False(t, schema["type"] == nil && schema["anyOf"] == nil && schema["allOf"] == nil && schema["$ref"] == nil, "%s: parameter %v without a typed schema", where, param["name"])
			}
		}
	}
}

func findSuccess(responses map[string]any) map[string]any {
	for code, raw := range responses {
		if strings.HasPrefix(code, "2") || strings.HasPrefix(code, "3") {
			if op, _ := raw.(map[string]any); op != nil {
				return op
			}
		}
	}
	return nil
}

func responseSchema(response map[string]any) map[string]any {
	content, _ := response["content"].(map[string]any)
	jsonBody, _ := content["application/json"].(map[string]any)
	if jsonBody == nil {
		return nil
	}
	schema, _ := jsonBody["schema"].(map[string]any)
	return schema
}

func isNoContent(response map[string]any) bool {
	_, hasContent := response["content"]
	return !hasContent
}

func isErrorRef(schema map[string]any) bool {
	if schema == nil {
		return false
	}
	ref, _ := schema["$ref"].(string)
	return ref == "#/components/schemas/Error"
}

func derivedSummary(method, path string) string {
	parts := []string{}
	for _, segment := range strings.Split(strings.Trim(path, "/"), "/") {
		if segment == "" || segment == "api" || strings.HasPrefix(segment, "{") {
			continue
		}
		parts = append(parts, segment)
	}
	return strings.ToUpper(method) + " " + strings.Join(parts, " ")
}

func checkNoPlaceholders(t *testing.T, node any, at string) {
	t.Helper()
	switch value := node.(type) {
	case map[string]any:
		if !assert.NotEmpty(t, value, "%s: empty schema object", at) {
			return
		}
		for key, item := range value {
			assert.False(t, key == "additionalProperties" && item == true, "%s: additionalProperties: true placeholder", at)
			checkNoPlaceholders(t, item, at+"."+key)
		}
	case []any:
		for i, item := range value {
			checkNoPlaceholders(t, item, fmt.Sprintf("%s[%d]", at, i))
		}
	}
}

func countSentences(text string) int {
	count := 0
	for _, sentence := range strings.Split(text, ". ") {
		if strings.TrimSpace(sentence) != "" {
			count++
		}
	}
	return count
}

// codeToStatuses mirrors the generator's map: every documented error
// status must have a code, and every listed code must be documented.
var codeToStatuses = map[string][]string{
	"invalid":                  {"400"},
	"validation":               {"400", "422"},
	"invalid-credentials":      {"401"},
	"totp-required":            {"401"},
	"unauthenticated":          {"401"},
	"forbidden":                {"403"},
	"password-change-required": {"403"},
	"not-found":                {"404"},
	"failed":                   {"500"},
}

func checkErrorConsistency(t *testing.T, where string, op map[string]any) {
	t.Helper()
	responses, _ := op["responses"].(map[string]any)
	documented := map[string]bool{}
	for status := range responses {
		if status >= "400" && status != "413" {
			documented[status] = true
		}
	}
	want := map[string]bool{}
	rawCodes, _ := op["x-error-codes"].([]any)
	if !assert.NotEmpty(t, rawCodes, "%s: no x-error-codes", where) {
		return
	}
	for _, raw := range rawCodes {
		code, _ := raw.(string)
		for _, status := range codeToStatuses[code] {
			want[status] = true
		}
		_, known := codeToStatuses[code]
		assert.True(t, known, "%s: unknown error code %q", where, code)
	}
	for status := range documented {
		assert.True(t, want[status], "%s: response %s documented but no listed code produces it (codes %v)", where, status, rawCodes)
	}
	for status := range want {
		assert.True(t, documented[status], "%s: code produces status %s but it is not documented (codes %v)", where, status, rawCodes)
	}
	if responses["413"] != nil {
		hasFailed := false
		for _, raw := range rawCodes {
			if raw == "failed" {
				hasFailed = true
			}
		}
		assert.True(t, hasFailed, "%s: 413 documented without the failed code", where)
	}
}

func checkSchemaNames(t *testing.T, schemas map[string]any) {
	t.Helper()
	for name := range schemas {
		assert.NotEmpty(t, name, "component %q is not a public PascalCase name", name)
		assert.GreaterOrEqual(t, name[0], byte('A'), "component %q is not a public PascalCase name", name)
		assert.LessOrEqual(t, name[0], byte('Z'), "component %q is not a public PascalCase name", name)
		assert.False(t, strings.HasSuffix(name, "Dto"), "component %q keeps the internal Dto suffix", name)
		assert.False(t, strings.HasSuffix(name, "DTO"), "component %q keeps the internal Dto suffix", name)
	}
}

var decimalExamplePattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?$`)

// checkExamplesValidate validates every property example against the
// property's own schema (with the JSON Schema validator, format assertions
// on), and every amount-shaped example against the decimal pattern.
func checkExamplesValidate(t *testing.T, specBytes []byte, schemas map[string]any) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(specBytes))
	decoder.UseNumber()
	var root any
	err := decoder.Decode(&root)
	require.NoError(t, err)
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	err = compiler.AddResource("spec.json", root)
	require.NoError(t, err)
	for name, raw := range schemas {
		schema, _ := raw.(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		for field, rawProperty := range properties {
			property, _ := rawProperty.(map[string]any)
			examples, _ := property["examples"].([]any)
			if len(examples) == 0 {
				continue
			}
			where := "spec.json#/components/schemas/" + name + "/properties/" + field
			compiled, err := compiler.Compile(where)
			require.NoError(t, err, "%s does not compile as a schema: %v", where, err)
			for _, example := range examples {
				err := compiled.Validate(example)
				require.NoError(t, err, "%s example %v does not validate against its schema: %v", where, example, err)
			}
		}
		checkAmountExamples(t, name, schema)
	}
}

func checkAmountExamples(t *testing.T, schemaName string, schema map[string]any) {
	t.Helper()
	properties, _ := schema["properties"].(map[string]any)
	for field, rawProperty := range properties {
		property, _ := rawProperty.(map[string]any)
		pattern, _ := property["pattern"].(string)
		if pattern == "" {
			continue
		}
		examples, _ := property["examples"].([]any)
		for _, raw := range examples {
			example, _ := raw.(string)
			assert.True(t, decimalExamplePattern.MatchString(example), "component %s property %q amount example %q is not a plain decimal string", schemaName, field, example)
		}
	}
}

// checkExamples requires every scalar property to carry at least one
// example, and rejects filler values.
func checkExamples(t *testing.T, schemas map[string]any) {
	t.Helper()
	for name, raw := range schemas {
		schema, _ := raw.(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		for field, rawProperty := range properties {
			property, _ := rawProperty.(map[string]any)
			if _, isRef := property["$ref"]; isRef {
				continue
			}
			if _, isEnum := property["enum"]; isEnum {
				continue
			}
			examples, _ := property["examples"].([]any)
			if len(examples) == 0 {
				if _, isObject := property["properties"]; isObject {
					continue
				}
				if _, isArray := property["items"]; isArray {
					continue
				}
				assert.Fail(t, fmt.Sprintf("component %s property %q has no example", name, field))
				continue
			}
			for _, example := range examples {
				text, isText := example.(string)
				assert.False(t, isText && (text == "string" || text == ""), "component %s property %q example is a filler %q", name, field, text)
				number, isNumber := example.(float64)
				assert.False(t, isNumber && number == 0, "component %s property %q example is 0", name, field)
			}
		}
	}
}

func normaliseWords(text string) string {
	var builder strings.Builder
	for _, r := range strings.ToLower(text) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' {
			builder.WriteRune(r)
		} else if r == '-' || r == '_' {
			builder.WriteRune(' ')
		}
	}
	return strings.Join(strings.Fields(builder.String()), " ")
}

func humanisedField(name string) string {
	var words []string
	var current []rune
	flush := func() {
		if len(current) > 0 {
			words = append(words, strings.ToLower(string(current)))
			current = current[:0]
		}
	}
	for i, r := range name {
		if r == '-' || r == '_' {
			flush()
			continue
		}
		if r >= 'A' && r <= 'Z' && i > 0 && len(current) > 0 {
			flush()
		}
		current = append(current, r)
	}
	flush()
	return strings.Join(words, " ")
}

func checkPropertiesDescribed(t *testing.T, schemas map[string]any) {
	t.Helper()
	for name, raw := range schemas {
		schema, _ := raw.(map[string]any)
		properties, _ := schema["properties"].(map[string]any)
		for field, rawProperty := range properties {
			property, _ := rawProperty.(map[string]any)
			description, _ := property["description"].(string)
			if !assert.NotEmpty(t, description, "component %s property %q has no description", name, field) {
				continue
			}
			assert.GreaterOrEqual(t, len(strings.Fields(description)), 4, "component %s property %q description too short to document meaning: %q", name, field, description)
			normalised := normaliseWords(description)
			normalised = strings.TrimPrefix(normalised, "the ")
			assert.NotEqual(t, humanisedField(field), normalised, "component %s property %q description only restates the field name: %q", name, field, description)
		}
	}
}

func enumValues(errorSchema map[string]any) []string {
	properties, _ := errorSchema["properties"].(map[string]any)
	code, _ := properties["code"].(map[string]any)
	values, _ := code["enum"].([]any)
	out := []string{}
	for _, value := range values {
		if text, ok := value.(string); ok {
			out = append(out, text)
		}
	}
	return out
}
