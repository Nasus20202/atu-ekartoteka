package swagger

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type genEnum string

type innerRef struct {
	Note string `json:"note"`
}

type outer struct {
	ID       string          `json:"id"`
	Count    int             `json:"count"`
	Big      int64           `json:"big"`
	Small    uint8           `json:"small"`
	Ratio    float64         `json:"shareRatio"`
	Active   bool            `json:"isActive"`
	When     time.Time       `json:"when"`
	Amount   decimal.Decimal `json:"totalAmount"`
	Raw      json.RawMessage `json:"raw"`
	Tags     []string        `json:"tags"`
	Scores   map[string]int  `json:"scores"`
	ByIndex  map[int]string  `json:"byIndex"`
	Inner    innerRef        `json:"inner"`
	InnerPtr *innerRef       `json:"innerPtr"`
	NotePtr  *string         `json:"notePtr"`
	State    genEnum         `json:"state"`
	Optional string          `json:"optional,omitempty"`
	Hidden   string          `json:"-"`
	NoTag    string
	Anything any           `json:"anything"`
	Duration time.Duration `json:"duration"`
}

type embeddedBase struct {
	Base string `json:"base"`
}

type withEmbed struct {
	embeddedBase
	Own string `json:"own"`
}

type recursive struct {
	Child *recursive `json:"child"`
	Name  string     `json:"name"`
}

type genericBox[T any] struct {
	Value T `json:"value"`
}

type widgetDto struct {
	Name string `json:"name"`
}

type widget struct {
	Name string `json:"name"`
}

type Dto struct {
	Name string `json:"name"`
}

func TestSchemaForKinds(t *testing.T) {
	httpx.EnumTypes[reflect.TypeOf(genEnum(""))] = []string{"ON", "OFF"}
	g := newSchemaGenerator()

	cases := []struct {
		name string
		typ  reflect.Type
		want string // substring expected in the marshaled schema
	}{
		{"nil", nil, `"type":"object"`},
		{"time", reflect.TypeOf(time.Time{}), `"format":"date-time"`},
		{"duration", reflect.TypeOf(time.Duration(0)), `"type":"string"`},
		{"bytes", reflect.TypeOf([]byte(nil)), `"format":"byte"`},
		{"raw", reflect.TypeOf(json.RawMessage{}), `"format":"byte"`},
		{"decimal", reflect.TypeOf(decimal.Decimal{}), `"pattern":"^-?[0-9]+(\\.[0-9]+)?$"`},
		{"decimal ptr", reflect.TypeOf((*decimal.Decimal)(nil)), `"pattern":"^-?[0-9]+(\\.[0-9]+)?$"`},
		{"bool", reflect.TypeOf(true), `"type":"boolean"`},
		{"int", reflect.TypeOf(int(0)), `"type":"integer"`},
		{"int64", reflect.TypeOf(int64(0)), `"format":"int64"`},
		{"uint8", reflect.TypeOf(uint8(0)), `"type":"integer"`},
		{"float", reflect.TypeOf(float64(0)), `"type":"number"`},
		{"slice", reflect.TypeOf([]string{}), `"type":"array"`},
		{"map string", reflect.TypeOf(map[string]int{}), `"additionalProperties"`},
		{"map int key", reflect.TypeOf(map[int]string{}), `"type":"object"`},
		{"enum", reflect.TypeOf(genEnum("")), `"enum":["ON","OFF"]`},
		{"interface", reflect.TypeOf((*any)(nil)).Elem(), `"type":"object"`},
		{"struct ref", reflect.TypeOf(innerRef{}), `"$ref":"#/components/schemas/InnerRef"`},
		{"string ptr", reflect.TypeOf((*string)(nil)), `"nullable":true`},
		{"struct ptr", reflect.TypeOf((*innerRef)(nil)), `"anyOf"`},
	}
	for _, tc := range cases {
		schema := g.schemaFor(tc.typ)
		raw, _ := json.Marshal(schema)
		if !contains(string(raw), tc.want) {
			t.Errorf("%s: schema %s lacks %s", tc.name, raw, tc.want)
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (func() bool {
		for i := 0; i+len(sub) <= len(s); i++ {
			if s[i:i+len(sub)] == sub {
				return true
			}
		}
		return false
	})()
}

func TestObjectSchemaFields(t *testing.T) {
	g := newSchemaGenerator()
	g.components["Pagination"] = map[string]any{"type": "object"}
	schema := g.schemaFor(reflect.TypeOf(outer{}))
	ref, _ := schema["$ref"].(string)
	if ref != "#/components/schemas/Outer" {
		t.Fatalf("ref = %q", ref)
	}
	comp := g.components["Outer"].(map[string]any)
	props := comp["properties"].(map[string]any)
	if _, ok := props["hidden"]; ok {
		t.Error("json:- field must be omitted")
	}
	required := comp["required"].([]string)
	for _, name := range required {
		if name == "optional" {
			t.Error("omitempty field must not be required")
		}
	}
	if _, ok := props["noTag"]; !ok {
		t.Error("untagged field must use lowerFirst name")
	}
	inner, _ := props["inner"].(map[string]any)
	if _, ok := inner["allOf"]; !ok {
		t.Errorf("ref field must be wrapped in allOf: %v", inner)
	}
	if inner["description"] == "" {
		t.Error("ref field must carry a description")
	}
	if _, ok := props["totalAmount"].(map[string]any)["example"]; !ok {
		t.Error("amount example missing")
	}
}

func TestEmbeddedAndRecursiveTypes(t *testing.T) {
	g := newSchemaGenerator()
	schema := g.schemaFor(reflect.TypeOf(withEmbed{}))
	comp := g.components["WithEmbed"].(map[string]any)
	_ = schema
	props := comp["properties"].(map[string]any)
	if _, ok := props["base"]; !ok {
		t.Errorf("embedded field not flattened: %v", props)
	}

	g2 := newSchemaGenerator()
	g2.schemaFor(reflect.TypeOf(recursive{}))
	g2.finish()
	rec := g2.components["Recursive"].(map[string]any)
	example := rec["example"].(map[string]any)
	child := example["child"].(map[string]any)
	if child["id"] != "cmiqi2top0006x0ko1234abcd" {
		t.Errorf("recursive example must terminate with an id stub: %v", child)
	}
}

func TestTypeNames(t *testing.T) {
	cases := map[reflect.Type]string{
		reflect.TypeOf(widgetDto{}):          "Widget",
		reflect.TypeOf(widget{}):             "Widget",
		reflect.TypeOf(Dto{}):                "Swagger",
		reflect.TypeOf("x"):                  "",
		reflect.TypeOf(genericBox[int]{}):    "GenericBoxInt",
		reflect.TypeOf(genericBox[string]{}): "GenericBoxString",
	}
	for typ, want := range cases {
		if got := typeName(typ); got != want {
			t.Errorf("%s: typeName = %q, want %q", typ, got, want)
		}
	}
}

func TestRegisterCollisionNames(t *testing.T) {
	g := newSchemaGenerator()
	g.components["Pagination"] = map[string]any{"type": "object"}
	g.schemaFor(reflect.TypeOf(widgetDto{}))
	g.schemaFor(reflect.TypeOf(widget{}))
	if _, ok := g.components["Widget"]; !ok {
		t.Error("first Widget missing")
	}
	found := false
	for name := range g.components {
		if name != "Widget" && contains(name, "Widget") {
			found = true
		}
	}
	if !found {
		t.Errorf("collision-disambiguated Widget missing: %v", keysOf(g.components))
	}
}

func keysOf(m map[string]any) []string {
	out := []string{}
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestEffectiveErrorCodes(t *testing.T) {
	pub := httpx.Route{Method: "GET", Path: "/api/x", Policy: "Public"}
	if codes := effectiveErrorCodes(pub, httpx.RouteSchema{}); len(codes) != 1 || codes[0] != httpx.CodeFailed {
		t.Errorf("public codes = %v", codes)
	}
	user := httpx.Route{Method: "GET", Path: "/api/y", Policy: "User"}
	userCodes := effectiveErrorCodes(user, httpx.RouteSchema{ErrorCodes: []string{httpx.CodeNotFound}})
	if !contains2(userCodes, httpx.CodeUnauthenticated) || !contains2(userCodes, httpx.CodeNotFound) {
		t.Errorf("user codes = %v", userCodes)
	}
	adminPost := httpx.Route{Method: "POST", Path: "/api/z", Policy: "Admin"}
	adminCodes := effectiveErrorCodes(adminPost, httpx.RouteSchema{ErrorCodes: []string{httpx.CodeInvalid}})
	if !contains2(adminCodes, httpx.CodeForbidden) || !contains2(adminCodes, httpx.CodeUnauthenticated) {
		t.Errorf("admin codes = %v", adminCodes)
	}
}

func contains2(list []string, want string) bool {
	for _, item := range list {
		if item == want {
			return true
		}
	}
	return false
}

func TestFinishFillsExamplesAndDescriptions(t *testing.T) {
	g := newSchemaGenerator()
	g.schemaFor(reflect.TypeOf(outer{}))
	g.finish()
	for name, raw := range g.components {
		schema := raw.(map[string]any)
		if schema["example"] == nil {
			t.Errorf("component %s has no example after finish", name)
		}
		if schema["description"] == nil {
			t.Errorf("component %s has no description after finish", name)
		}
	}
}

type exampleProbe struct {
	EmailField    string  `json:"email"`
	AddressField  string  `json:"address"`
	NameField     string  `json:"name"`
	OwnerField    string  `json:"owner"`
	PasswordField string  `json:"password"`
	DateFromField string  `json:"dateFrom"`
	CountField    int     `json:"count"`
	PercentField  int     `json:"turnoutPercent"`
	PageField     int     `json:"page"`
	LimitField    int     `json:"limit"`
	YearField     int     `json:"year"`
	RatioField    float64 `json:"shareRatio"`
	PercentFloat  float64 `json:"turnoutBySharePercent"`
	StateField    genEnum `json:"state"`
	TaggedInt     int     `json:"taggedInt" example:"7"`
	TaggedFloat   float64 `json:"taggedFloat" example:"2.5"`
	TaggedBool    bool    `json:"taggedBool" example:"false"`
	TaggedText    string  `json:"taggedText" example:"hello"`
}

func TestFieldExampleBranches(t *testing.T) {
	g := newSchemaGenerator()
	g.schemaFor(reflect.TypeOf(exampleProbe{}))
	comp := g.components["ExampleProbe"].(map[string]any)
	props := comp["properties"].(map[string]any)
	checks := map[string]any{
		"email":       "jan.kowalski@example.pl",
		"address":     "Lipowa 5/1",
		"name":        "Jan Kowalski",
		"owner":       "Jan Kowalski",
		"password":    "SekretneHaslo1!",
		"dateFrom":    "2025-01-01",
		"count":       3,
		"page":        1,
		"limit":       20,
		"year":        2025,
		"taggedInt":   int64(7),
		"taggedFloat": 2.5,
		"taggedBool":  false,
		"taggedText":  "hello",
	}
	for field, want := range checks {
		prop := props[field].(map[string]any)
		if prop["example"] != want {
			t.Errorf("%s example = %v, want %v", field, prop["example"], want)
		}
	}
	// Integer percent and float ratio use their numeric branches.
	if got := props["turnoutPercent"].(map[string]any)["example"]; got != 62 {
		t.Errorf("percent example = %v", got)
	}
	if got := props["shareRatio"].(map[string]any)["example"]; got != 0.0423 {
		t.Errorf("ratio example = %v", got)
	}
	if got := props["turnoutBySharePercent"].(map[string]any)["example"]; got != 62.5 {
		t.Errorf("float percent example = %v", got)
	}
}

func TestExampleForSchemaShapes(t *testing.T) {
	g := newSchemaGenerator()
	g.schemaFor(reflect.TypeOf(outer{}))
	g.finish()
	for name, raw := range g.components {
		schema := raw.(map[string]any)
		if schema["example"] == nil {
			t.Errorf("component %s missing example", name)
		}
	}
	outerSchema := g.components["Outer"].(map[string]any)
	example := outerSchema["example"].(map[string]any)
	if example["totalAmount"] != "1250.00" {
		t.Errorf("amount example = %v", example["totalAmount"])
	}
}
