package swagger

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// schemaGenerator reflects Go types into JSON schemas, collecting named
// types into components.schemas. It is the spec's source of truth for DTO
// shapes: fields, required-ness (no omitempty), nullability (pointers),
// enums (httpx.EnumTypes) and the money/time formats are all derived from
// the types the handlers actually decode and return.
type schemaGenerator struct {
	components map[string]any
	byType     map[reflect.Type]string
}

func newSchemaGenerator() *schemaGenerator {
	return &schemaGenerator{
		components: map[string]any{},
		byType:     map[reflect.Type]string{},
	}
}

var (
	timeType     = reflect.TypeOf(time.Time{})
	durationType = reflect.TypeOf(time.Duration(0))
	rawBytesType = reflect.TypeOf([]byte(nil))
)

const decimalPattern = `^-?[0-9]+(\.[0-9]+)?$`

// schemaFor returns the schema for t, registering named types as components.
func (g *schemaGenerator) schemaFor(t reflect.Type) map[string]any {
	if t == nil {
		return map[string]any{"type": "object"}
	}
	if t == timeType {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	if t == durationType {
		return map[string]any{"type": "string"}
	}
	if t == rawBytesType || (t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8) {
		return map[string]any{"type": "string", "format": "byte"}
	}
	if t.String() == "decimal.Decimal" || t.String() == "*decimal.Decimal" {
		return map[string]any{"type": "string", "pattern": decimalPattern}
	}
	if t.String() == "isotime.Time" || t.String() == "*isotime.Time" {
		return map[string]any{"type": "string", "format": "date-time"}
	}
	switch t.Kind() {
	case reflect.Pointer:
		inner := g.schemaFor(t.Elem())
		if ref, ok := inner["$ref"].(string); ok {
			return map[string]any{"anyOf": []any{map[string]any{"$ref": ref}, map[string]any{"type": "null"}}}
		}
		out := cloneSchema(inner)
		out["nullable"] = true
		return out
	case reflect.Slice, reflect.Array:
		return map[string]any{"type": "array", "items": g.schemaFor(t.Elem())}
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			return map[string]any{"type": "object"}
		}
		return map[string]any{"type": "object", "additionalProperties": g.schemaFor(t.Elem())}
	case reflect.Struct:
		if name := typeName(t); name != "" {
			return map[string]any{"$ref": "#/components/schemas/" + g.register(t, name)}
		}
		return g.objectSchema(t, "")
	case reflect.String:
		if values, ok := httpx.EnumTypes[t]; ok {
			return map[string]any{"type": "string", "enum": stringsToAny(values)}
		}
		if name := typeName(t); name != "" {
			return map[string]any{"$ref": "#/components/schemas/" + g.register(t, name)}
		}
		return map[string]any{"type": "string"}
	case reflect.Bool:
		return map[string]any{"type": "boolean"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		schema := map[string]any{"type": "integer"}
		if t.Bits() == 64 {
			schema["format"] = "int64"
		}
		return schema
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return map[string]any{"type": "integer", "format": "int64"}
	case reflect.Float32, reflect.Float64:
		return map[string]any{"type": "number"}
	case reflect.Interface:
		return map[string]any{"type": "object"}
	default:
		return map[string]any{"type": "string"}
	}
}

func cloneSchema(schema map[string]any) map[string]any {
	out := make(map[string]any, len(schema))
	for key, value := range schema {
		out[key] = value
	}
	return out
}

func stringsToAny(values []string) []any {
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = value
	}
	return out
}

// register adds t to components under a unique name and returns the name.
// On a collision the package segment disambiguates ("ApartmentsPage");
// the manually added Pagination component always keeps the bare name.
func (g *schemaGenerator) register(t reflect.Type, wanted string) string {
	if name, ok := g.byType[t]; ok {
		return name
	}
	name := wanted
	base := wanted
	if _, taken := g.components[name]; taken && pkgSegment(t) != "" {
		base = pkgSegment(t) + wanted
		name = base
	}
	for suffix := 2; ; suffix++ {
		if _, taken := g.components[name]; !taken {
			break
		}
		name = fmt.Sprintf("%s%d", base, suffix)
	}
	g.byType[t] = name
	// Placeholder first so recursive types terminate.
	g.components[name] = map[string]any{"type": "object"}
	if t.Kind() == reflect.String {
		if values, ok := httpx.EnumTypes[t]; ok {
			g.components[name] = map[string]any{"type": "string", "enum": stringsToAny(values)}
		} else {
			g.components[name] = map[string]any{"type": "string"}
		}
		return name
	}
	schema := g.objectSchema(t, name)
	if doc := schemaDocs[name]; doc != "" {
		schema["description"] = doc
	}
	g.components[name] = schema
	return name
}

func (g *schemaGenerator) objectSchema(t reflect.Type, owner string) map[string]any {
	properties := map[string]any{}
	required := []string{}
	for i := range t.NumField() {
		field := t.Field(i)
		if field.PkgPath != "" && !field.Anonymous {
			continue
		}
		tag := field.Tag.Get("json")
		name, options := parseJSONTag(tag, field.Name)
		if name == "-" {
			continue
		}
		if field.Anonymous && tag == "" {
			if field.Type.Kind() == reflect.Struct {
				inner := g.objectSchema(field.Type, owner)
				for key, value := range inner["properties"].(map[string]any) {
					properties[key] = value
				}
				required = append(required, inner["required"].([]string)...)
				continue
			}
		}
		schema := g.schemaFor(field.Type)
		description := fieldDescription(field, owner, name)
		example := fieldExample(field, schema, owner, name)
		if ref, isRef := schema["$ref"]; isRef {
			schema = map[string]any{
				"allOf":       []any{map[string]any{"$ref": ref}},
				"description": description,
			}
			if example != nil {
				schema["example"] = example
			}
		} else {
			schema["description"] = description
			if example != nil {
				schema["example"] = example
			}
		}
		properties[name] = schema
		if !strings.Contains(options, "omitempty") {
			required = append(required, name)
		}
	}
	schema := map[string]any{"type": "object"}
	if len(properties) > 0 {
		schema["properties"] = properties
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}
