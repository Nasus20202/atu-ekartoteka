package swagger

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/shopspring/decimal"
	"github.com/swaggest/jsonschema-go"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

var decimalType = reflect.TypeOf(decimal.Decimal{})

// decimalPattern is the shape of a money or quantity string: a plain
// decimal number, never an exponent or a thousands separator.
const decimalPattern = `^-?[0-9]+(\.[0-9]+)?$`

// alwaysQualified names are shared by several list answers, so their
// components always carry the package name ("ApartmentsPagination").
var alwaysQualified = map[string]bool{"Pagination": true}

// componentName names a reflected type's component the way the API has
// always named them: the bare type name without a Dto suffix. A clash
// with another type falls back to the package-qualified name, then to a
// number. Instantiated generics keep both parts ("ActionResultRegisteredBody").
func componentName() func(reflect.Type, string) string {
	owners := map[string]reflect.Type{}
	return func(t reflect.Type, _ string) string {
		bare := publicName(t)
		base := bare
		if owner, taken := owners[bare]; alwaysQualified[bare] || (taken && owner != t) {
			base = pascal(pkgName(t)) + bare
		}
		name := base
		for suffix := 2; ; suffix++ {
			if owner, taken := owners[name]; !taken || owner == t {
				break
			}
			name = fmt.Sprintf("%s%d", base, suffix)
		}
		owners[name] = t
		return name
	}
}

func publicName(t reflect.Type) string {
	name := t.Name()
	if name == "Dto" || name == "DTO" {
		return pascal(pkgName(t))
	}
	if open := strings.Index(name, "["); open >= 0 {
		inner := name[open+1 : len(name)-1]
		inner = inner[strings.LastIndex(inner, ".")+1:]
		name = name[:open] + pascal(stripDto(inner))
	}
	return pascal(stripDto(name))
}

func stripDto(name string) string {
	for _, suffix := range []string{"Dto", "DTO"} {
		if len(name) > len(suffix) && strings.HasSuffix(name, suffix) {
			return strings.TrimSuffix(name, suffix)
		}
	}
	return name
}

func pascal(name string) string {
	if name == "" {
		return ""
	}
	return strings.ToUpper(name[:1]) + name[1:]
}

// pkgName is the PascalCase name of the package a type comes from.
func pkgName(t reflect.Type) string {
	parts := strings.Split(t.PkgPath(), "/")
	return parts[len(parts)-1]
}

// enumSchemas gives the named string types of httpx.EnumTypes their values.
func enumSchemas(params jsonschema.InterceptSchemaParams) (bool, error) {
	if params.Processed {
		return false, nil
	}
	t := params.Value.Type()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if values, ok := httpx.EnumTypes[t]; ok {
		enum := make([]any, len(values))
		for i, value := range values {
			enum[i] = value
		}
		params.Schema.WithEnum(enum...)
	}
	return false, nil
}

// fixedArrays gives a Go array its exact length: the API answers a fixed
// set of values, such as the twelve months of a year, as that many items.
func fixedArrays(params jsonschema.InterceptSchemaParams) (bool, error) {
	if params.Processed {
		return false, nil
	}
	t := params.Value.Type()
	if t.Kind() == reflect.Array {
		params.Schema.WithMinItems(int64(t.Len())).WithMaxItems(int64(t.Len()))
	}
	return false, nil
}

// amountPatterns marks the decimal-string fields (money, quantities) with
// the decimal pattern, once their property schema is reflected.
func amountPatterns(params jsonschema.InterceptPropParams) error {
	if !params.Processed {
		return nil
	}
	t := params.Field.Type
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == decimalType {
		params.PropertySchema.WithPattern(decimalPattern)
	}
	return nil
}

// collectionsAreNotNullable keeps slices, arrays and maps non-nullable, as
// the API answers them: an empty collection is [] or {}, never null.
func collectionsAreNotNullable(params jsonschema.InterceptNullabilityParams) {
	if !params.NullAdded || params.Type == nil {
		return
	}
	if kind := params.Type.Kind(); kind == reflect.Slice || kind == reflect.Array || kind == reflect.Map {
		params.Schema.RemoveType(jsonschema.Null)
	}
}
