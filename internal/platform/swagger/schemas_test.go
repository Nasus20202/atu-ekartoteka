package swagger

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Test-only types: their package is this one, so their component names
// are predictable.
type (
	Pagination  struct{}
	Decimal     struct{}
	SwaggerPage struct{}
	fooDto      struct{}
	bareDTO     struct{}
	Dto         struct{}
	wrap[T any] struct{ V T }
)

type testKind string

func TestPublicNameStripsDtoSuffixesAndNamesPackageDtos(t *testing.T) {
	cases := map[reflect.Type]string{
		reflect.TypeOf(fooDto{}):          "Foo",
		reflect.TypeOf(bareDTO{}):         "Bare",
		reflect.TypeOf(Dto{}):             "Swagger",
		reflect.TypeOf(Pagination{}):      "Pagination",
		reflect.TypeOf(wrap[fooDto]{}):    "WrapFoo",
		reflect.TypeOf(httpx.Route{}):     "Route",
		reflect.TypeOf(recordBody{}):      "RecordBody",
		reflect.TypeOf(decimal.Decimal{}): "Decimal",
		reflect.TypeOf(struct{ A int }{}): "",
	}
	for typ, want := range cases {
		if got := publicName(typ); got != want {
			t.Errorf("publicName(%v) = %q, want %q", typ, got, want)
		}
	}
}

func TestComponentNameQualifiesClashesAndAlwaysQualifiedNames(t *testing.T) {
	name := componentName()
	if got := name(reflect.TypeOf(Pagination{}), ""); got != "SwaggerPagination" {
		t.Errorf("Pagination = %q, want the package-qualified name", got)
	}
	if got := name(reflect.TypeOf(decimal.Decimal{}), ""); got != "Decimal" {
		t.Errorf("decimal.Decimal = %q, want the bare name", got)
	}
	if got := name(reflect.TypeOf(Decimal{}), ""); got != "SwaggerDecimal" {
		t.Errorf("clashing Decimal = %q, want the package-qualified name", got)
	}
	if got := name(reflect.TypeOf(Decimal{}), ""); got != "SwaggerDecimal" {
		t.Errorf("the same type named twice = %q, want a stable name", got)
	}
	// A third type whose qualified name is already taken gets a number.
	if got := name(reflect.TypeOf(SwaggerPage{}), ""); got != "SwaggerPage" {
		t.Errorf("SwaggerPage = %q", got)
	}
	if got := name(reflect.TypeOf(Pagination{}), ""); got != "SwaggerPagination" {
		t.Errorf("Pagination again = %q, want a stable name", got)
	}
}

func TestStripDtoAndPascal(t *testing.T) {
	stripCases := map[string]string{"UserDto": "User", "PaymentDTO": "Payment", "Dto": "Dto", "Plain": "Plain"}
	for in, want := range stripCases {
		if got := stripDto(in); got != want {
			t.Errorf("stripDto(%q) = %q, want %q", in, got, want)
		}
	}
	if got := pascal("users"); got != "Users" {
		t.Errorf("pascal(users) = %q", got)
	}
	if got := pascal(""); got != "" {
		t.Errorf("pascal(empty) = %q", got)
	}
	if got := pkgName(reflect.TypeOf(decimal.Decimal{})); got != "decimal" {
		t.Errorf("pkgName(decimal) = %q", got)
	}
}

func TestEnumTypesAreInlinedWithTheirValues(t *testing.T) {
	httpx.EnumTypes[reflect.TypeOf(testKind(""))] = []string{"alpha", "beta"}
	defer delete(httpx.EnumTypes, reflect.TypeOf(testKind("")))

	type kindBody struct {
		Kind testKind `json:"kind" description:"The kind of the thing under test." required:"true"`
	}
	routes := []httpx.Route{{Method: http.MethodGet, Path: "/api/kinds", Policy: "Public"}}
	schemas := map[string]httpx.RouteSchema{"GET /api/kinds": {Response: kindBody{}}}
	doc := buildTestSpec(t, routes, schemas)

	response := doc.Paths["/api/kinds"]["get"]
	if response == nil {
		t.Fatal("GET /api/kinds is not documented")
	}
	kind, _ := doc.Components.Schemas["KindBody"]["properties"].(map[string]any)["kind"].(map[string]any)
	enum, _ := kind["enum"].([]any)
	if len(enum) != 2 || enum[0] != "alpha" || enum[1] != "beta" {
		t.Errorf("kind enum = %v, want the registered values inline", kind["enum"])
	}
}
