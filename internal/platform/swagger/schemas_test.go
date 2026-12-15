package swagger

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"

	"github.com/stretchr/testify/assert"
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
	t.Parallel()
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
		got := publicName(typ)
		assert.Equal(t, want, got, "publicName(%v) = %q, want %q", typ, got, want)
	}
}

func TestComponentNameQualifiesClashesAndAlwaysQualifiedNames(t *testing.T) {
	t.Parallel()
	name := componentName()
	got := name(reflect.TypeOf(Pagination{}), "")
	assert.Equal(t, "SwaggerPagination", got, "Pagination = %q, want the package-qualified name", got)
	got = name(reflect.TypeOf(decimal.Decimal{}), "")
	assert.Equal(t, "Decimal", got, "decimal.Decimal = %q, want the bare name", got)
	got = name(reflect.TypeOf(Decimal{}), "")
	assert.Equal(t, "SwaggerDecimal", got, "clashing Decimal = %q, want the package-qualified name", got)
	got = name(reflect.TypeOf(Decimal{}), "")
	assert.Equal(t, "SwaggerDecimal", got, "the same type named twice = %q, want a stable name", got)
	// A third type whose qualified name is already taken gets a number.
	got = name(reflect.TypeOf(SwaggerPage{}), "")
	assert.Equal(t, "SwaggerPage", got, "SwaggerPage = %q", got)
	got = name(reflect.TypeOf(Pagination{}), "")
	assert.Equal(t, "SwaggerPagination", got, "Pagination again = %q, want a stable name", got)
}

func TestStripDtoAndPascal(t *testing.T) {
	t.Parallel()
	stripCases := map[string]string{"UserDto": "User", "PaymentDTO": "Payment", "Dto": "Dto", "Plain": "Plain"}
	for in, want := range stripCases {
		got := stripDto(in)
		assert.Equal(t, want, got, "stripDto(%q) = %q, want %q", in, got, want)
	}
	got := pascal("users")
	assert.Equal(t, "Users", got, "pascal(users) = %q", got)
	got = pascal("")
	assert.Empty(t, got, "pascal(empty) = %q", got)
	got = pkgName(reflect.TypeOf(decimal.Decimal{}))
	assert.Equal(t, "decimal", got, "pkgName(decimal) = %q", got)
}

// Not parallel: it writes httpx.EnumTypes, which the other tests read.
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
	require.NotNil(t, response, "GET /api/kinds is not documented")
	kind, _ := doc.Components.Schemas["KindBody"]["properties"].(map[string]any)["kind"].(map[string]any)
	enum, _ := kind["enum"].([]any)
	assert.Len(t, enum, 2, "kind enum = %v, want the registered values inline", kind["enum"])
	assert.Equal(t, "alpha", enum[0], "kind enum = %v, want the registered values inline", kind["enum"])
	assert.Equal(t, "beta", enum[1], "kind enum = %v, want the registered values inline", kind["enum"])
}

func TestBuildSpecFixesArrayLengthAndMakesItNonNullable(t *testing.T) {
	t.Parallel()
	type monthlyBody struct {
		_      struct{}            `description:"Twelve monthly amounts."`
		Months [12]decimal.Decimal `json:"months" description:"One amount per month, January first." required:"true"`
	}
	routes := []httpx.Route{{Method: http.MethodPost, Path: "/api/monthly", Policy: "User"}}
	schemas := map[string]httpx.RouteSchema{
		"POST /api/monthly": {Request: monthlyBody{}, Response: monthlyBody{}, ErrorCodes: []string{httpx.CodeInvalid}},
	}
	doc := buildTestSpec(t, routes, schemas)
	properties, _ := doc.Components.Schemas["MonthlyBody"]["properties"].(map[string]any)
	months, _ := properties["months"].(map[string]any)
	assert.Equal(t, "array", months["type"], "months type = %v, want a non-nullable array", months["type"])
	assert.EqualValues(t, 12, months["minItems"], "months minItems = %v, want 12", months["minItems"])
	assert.EqualValues(t, 12, months["maxItems"], "months maxItems = %v, want 12", months["maxItems"])
}
