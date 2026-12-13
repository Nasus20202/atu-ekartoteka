package swagger

import (
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type plainString string

type probeBox[T any] struct{ V T }

func TestTypeNameRemainingBranches(t *testing.T) {
	if got := typeName(reflect.TypeOf(probeBox[time.Time]{})); got != "ProbeBoxTime" {
		t.Errorf("generic with dotted arg = %q", got)
	}
	if got := typeName(reflect.TypeOf(probeBox[int]{})); got != "ProbeBoxInt" {
		t.Errorf("generic with plain arg = %q", got)
	}
	if got := typeName(reflect.TypeOf(plainString(""))); got != "PlainString" {
		t.Errorf("named string = %q", got)
	}
	if got := pascal(""); got != "" {
		t.Errorf("pascal empty = %q", got)
	}
	if got := lowerFirst(""); got != "" {
		t.Errorf("lowerFirst empty = %q", got)
	}
	if name, _ := parseJSONTag(",omitempty", "FieldName"); name != "fieldName" {
		t.Errorf("empty json name = %q", name)
	}
	if name, opts := parseJSONTag("-", "FieldName"); name != "-" || opts != "" {
		t.Errorf("dash tag = %q %q", name, opts)
	}
	if segment := pkgSegment(reflect.TypeOf(42)); segment != "" {
		t.Errorf("pkg segment of builtin = %q", segment)
	}
}

func TestExampleForSchemaRemainingBranches(t *testing.T) {
	g := newSchemaGenerator()
	g.components["Target"] = map[string]any{"type": "object", "properties": map[string]any{
		"name": map[string]any{"type": "string"},
	}}
	g.components["NotAMap"] = "raw"

	checks := []struct {
		name   string
		schema map[string]any
		seen   map[string]bool
		want   any
	}{
		{"preset example", map[string]any{"example": "keep"}, nil, "keep"},
		{"ref seen", map[string]any{"$ref": "#/components/schemas/Target"}, map[string]bool{"Target": true}, map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}},
		{"ref missing", map[string]any{"$ref": "#/components/schemas/Ghost"}, nil, map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}},
		{"ref target", map[string]any{"$ref": "#/components/schemas/Target"}, nil, map[string]any{"name": "Lipowa 5/1"}},
		{"allOf first not a map", map[string]any{"allOf": []any{"x"}, "type": "integer"}, nil, 3},
		{"anyOf all null", map[string]any{"anyOf": []any{map[string]any{"type": "null"}}, "type": "boolean"}, nil, true},
		{"anyOf first typed", map[string]any{"anyOf": []any{map[string]any{"type": "null"}, map[string]any{"type": "number"}}}, nil, 0.0423},
		{"enum preferred", map[string]any{"enum": []any{"ZZZ", "APPROVED"}}, nil, "APPROVED"},
		{"enum first", map[string]any{"enum": []any{"ZZZ", "YYY"}}, nil, "ZZZ"},
		{"additional properties", map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "integer"}}, nil, map[string]any{"cmiqi2top0006x0ko1234abcd": 3}},
		{"empty object", map[string]any{"type": "object"}, nil, map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}},
		{"array without items", map[string]any{"type": "array"}, nil, []any{"cmiqi2top0006x0ko1234abcd"}},
		{"integer int64", map[string]any{"type": "integer", "format": "int64"}, nil, int64(2025)},
		{"date format", map[string]any{"type": "string", "format": "date"}, nil, "2025-01-01"},
		{"decimal pattern", map[string]any{"type": "string", "pattern": decimalPattern}, nil, "150.40"},
		{"default with properties", map[string]any{"properties": map[string]any{"n": map[string]any{"type": "integer"}}}, nil, map[string]any{"n": 3}},
		{"unknown kind", map[string]any{"type": "mystery"}, nil, "Lipowa 5/1"},
	}
	for _, tc := range checks {
		if got := g.exampleForSchema(tc.schema, tc.seen); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s = %v (%T), want %v", tc.name, got, got, tc.want)
		}
	}

	// finish() skips non-map components and adds the fallback description.
	g.finish()
	if g.components["NotAMap"] != "raw" {
		t.Errorf("raw component altered: %v", g.components["NotAMap"])
	}
	target := g.components["Target"].(map[string]any)
	if target["description"] == "" || target["example"] == nil {
		t.Errorf("finished target = %v", target)
	}
}

func TestFieldExampleRemainingBranches(t *testing.T) {
	g := newSchemaGenerator()
	probe := reflect.TypeOf(struct {
		UserID       string   `json:"userId"`
		ExternalID   string   `json:"externalId"`
		StartYear    int      `json:"startYear"`
		Other        string   `json:"other"`
		When         string   `json:"when"`
		Day          string   `json:"day"`
		Amount       string   `json:"amount"`
		Flag         bool     `json:"flag"`
		Total        int      `json:"total"`
		TotalPages   int      `json:"totalPages"`
		Ratio        float64  `json:"ratio"`
		Building     string   `json:"building"`
		Number       string   `json:"number"`
		PostalCode   string   `json:"postalCode"`
		City         string   `json:"city"`
		FileName     string   `json:"fileName"`
		Things       []string `json:"things"`
		Anything     any      `json:"anything"`
		Before       string   `json:"periodFrom"`
		PasswordHash string   `json:"passwordHash"`
	}{})
	schemas := map[string]map[string]any{
		"when":     {"type": "string", "format": "date-time"},
		"day":      {"type": "string", "format": "date"},
		"amount":   {"type": "string", "pattern": decimalPattern},
		"flag":     {"type": "boolean"},
		"total":    {"type": "integer"},
		"ratio":    {"type": "number"},
		"things":   {"type": "array"},
		"anything": {},
	}
	want := map[string]any{
		"userId":       "cmiqi2top0006x0ko1234abcd",
		"externalId":   "TEST01",
		"startYear":    2025,
		"when":         "2025-01-15T10:30:00.000Z",
		"day":          "2025-01-01",
		"amount":       "150.40",
		"flag":         true,
		"total":        42,
		"totalPages":   42,
		"ratio":        0.0423,
		"building":     "Lipowa 5",
		"number":       "5/1",
		"postalCode":   "00-001",
		"city":         "Warszawa",
		"fileName":     "rozliczenie-2025.pdf",
		"things":       nil,
		"anything":     nil,
		"other":        "Lipowa 5/1",
		"periodFrom":   "2025-01-01",
		"passwordHash": "SekretneHaslo1!",
	}
	for i := range probe.NumField() {
		field := probe.Field(i)
		jsonName, _ := parseJSONTag(field.Tag.Get("json"), field.Name)
		schema := schemas[jsonName]
		if schema == nil {
			schema = g.schemaFor(field.Type)
		}
		got := fieldExample(field, schema, "", jsonName)
		if !reflect.DeepEqual(got, want[jsonName]) {
			t.Errorf("%s = %v (%T), want %v", jsonName, got, got, want[jsonName])
		}
	}
}

func TestSchemaForRemainingKinds(t *testing.T) {
	g := newSchemaGenerator()
	if got := g.schemaFor(reflect.TypeOf(plainString(""))); got["$ref"] == nil {
		t.Errorf("named string kind = %v, want a $ref", got)
	}
	if got := g.schemaFor(reflect.TypeOf(map[int]string{})); got["type"] != "object" {
		t.Errorf("int-keyed map = %v", got)
	}
	if got := g.schemaFor(reflect.TypeOf(uint(3))); got["format"] != "int64" {
		t.Errorf("uint kind = %v", got)
	}
	if got := g.schemaFor(reflect.TypeOf(1.5)); got["type"] != "number" {
		t.Errorf("float kind = %v", got)
	}
	var anything any
	if got := g.schemaFor(reflect.TypeOf(&anything).Elem()); got["type"] != "object" {
		t.Errorf("interface kind = %v", got)
	}
	if got := g.schemaFor(reflect.TypeOf(make(chan int))); got["type"] != "string" {
		t.Errorf("chan kind = %v, want the string default", got)
	}
	embedded := g.schemaFor(reflect.TypeOf(struct {
		EmbedProbe
		Extra string `json:"extra"`
	}{}))
	if embedded["$ref"] != nil {
		t.Errorf("anonymous struct must inline, got $ref: %v", embedded)
	}
	props := embedded["properties"].(map[string]any)
	if props["since"] == nil || props["extra"] == nil {
		t.Errorf("embedded fields must flatten into properties: %v", props)
	}
}

func TestBuildSpecOperationDetails(t *testing.T) {
	minimum, maximum := 1.0, 99.0
	schemas := map[string]httpx.RouteSchema{
		"GET /api/votings/:votingId": {
			OperationID: "getVoting",
			Query:       &queryProbe{},
			PathParams: map[string]httpx.ParamDoc{
				"votingId": {Description: "The voting.", Format: "uuid", Example: "v1", Minimum: &minimum, Maximum: &maximum},
			},
		},
		"POST /api/votings": {
			Request: probeBox[int]{},
		},
	}
	spec := decodeSpec(t, BuildSpec([]httpx.Route{
		{Method: http.MethodGet, Path: "/api/votings/:votingId", Policy: httpx.Public.String()},
		{Method: http.MethodPost, Path: "/api/votings", Policy: httpx.Admin.String()},
		{Method: http.MethodPut, Path: "/api/unregistered", Policy: httpx.User.String()},
	}, schemas, "9.9.9"))
	paths := spec["paths"].(map[string]any)
	get := paths["/api/votings/{votingId}"].(map[string]any)["get"].(map[string]any)
	if get["operationId"] != "getVoting" {
		t.Errorf("operationId = %v", get["operationId"])
	}
	params := get["parameters"].([]any)
	var pathParam map[string]any
	for _, raw := range params {
		if p := raw.(map[string]any); p["name"] == "votingId" {
			pathParam = p
		}
	}
	if pathParam == nil || pathParam["description"] != "The voting." {
		t.Fatalf("path param = %v", pathParam)
	}
	schema := pathParam["schema"].(map[string]any)
	if schema["format"] != "uuid" || schema["example"] != "v1" || schema["minimum"] != 1.0 || schema["maximum"] != 99.0 {
		t.Errorf("path param schema = %v", schema)
	}
	if len(params) < 2 {
		t.Errorf("query parameters missing: %v", params)
	}
	post := paths["/api/votings"].(map[string]any)["post"].(map[string]any)
	if post["requestBody"] == nil {
		t.Errorf("registered request body missing: %v", post)
	}
	put := paths["/api/unregistered"].(map[string]any)["put"].(map[string]any)
	if put["requestBody"] == nil {
		t.Errorf("unregistered PUT must carry an empty object body: %v", put)
	}
}

func TestFieldExampleStringBranchesBySubstring(t *testing.T) {
	g := newSchemaGenerator()
	probe := reflect.TypeOf(struct {
		ContactEmail  string `json:"contactEmail"`
		StreetAddress string `json:"streetAddress"`
		ZipPostalCode string `json:"zipPostalCode"`
		CityName      string `json:"cityName"`
		SourceFile    string `json:"sourceFileName"`
		UserName      string `json:"userName"`
		Choice        string `json:"choice"`
		LabelText     string `json:"labelText"`
	}{})
	want := map[string]any{
		"contactEmail":   "jan.kowalski@example.pl",
		"streetAddress":  "Lipowa 5/1",
		"zipPostalCode":  "00-001",
		"cityName":       "Warszawa",
		"sourceFileName": "rozliczenie-2025.pdf",
		"userName":       "Jan Kowalski",
		"labelText":      "Lipowa 5/1",
	}
	for i := range probe.NumField() {
		field := probe.Field(i)
		jsonName, _ := parseJSONTag(field.Tag.Get("json"), field.Name)
		schema := g.schemaFor(field.Type)
		if jsonName == "choice" {
			schema = map[string]any{"type": "string", "enum": []any{"AGAINST", "FOR"}}
		}
		got := fieldExample(field, schema, "", jsonName)
		if jsonName == "choice" {
			if got != "FOR" {
				t.Errorf("enum preferred = %v, want FOR", got)
			}
			continue
		}
		if !reflect.DeepEqual(got, want[jsonName]) {
			t.Errorf("%s = %v, want %v", jsonName, got, want[jsonName])
		}
	}

	// The hand-written per-schema example wins over every fallback.
	ownerField := reflect.StructField{Name: "Title", Tag: reflect.StructTag(`json:"title"`)}
	if got := fieldExample(ownerField, map[string]any{"type": "string"}, "AnnualItem", "title"); got != "Zaliczka na media" {
		t.Errorf("owner example = %v", got)
	}
}

func TestRegisterNameCollisions(t *testing.T) {
	g := newSchemaGenerator()
	first := g.register(reflect.TypeOf(probeBox[int]{}), "Dup")
	second := g.register(reflect.TypeOf(probeBox[string]{}), "Dup")
	third := g.register(reflect.TypeOf(plainString("")), "Dup")
	if first != "Dup" {
		t.Errorf("first = %q, want Dup", first)
	}
	if second == first || third == second || third == first {
		t.Errorf("collisions must uniquify: %q %q %q", first, second, third)
	}
	// The package-prefixed name is tried before numeric suffixes.
	if second != "SwaggerDup" {
		t.Errorf("second = %q, want SwaggerDup", second)
	}
	if third != "SwaggerDup2" {
		t.Errorf("third = %q, want SwaggerDup2", third)
	}

	// A hand-written schema doc lands on the registered component.
	g2 := newSchemaGenerator()
	name := g2.register(reflect.TypeOf(probeBox[int]{}), "AnnualItem")
	component := g2.components[name].(map[string]any)
	if component["description"] == "" {
		t.Errorf("documented component = %v, want a description", component)
	}
}
