package swagger

import (
	"reflect"
	"strings"
)

// finish fills a realistic example (and a description where none was
// hand-written) on every component schema, after all types are
// registered, so nested references resolve to concrete values.
func (g *schemaGenerator) finish() {
	for name, raw := range g.components {
		schema, _ := raw.(map[string]any)
		if schema == nil {
			continue
		}
		if _, ok := schema["description"]; !ok {
			schema["description"] = "Object exchanged with the API; every field is documented below."
		}
		if _, ok := schema["example"]; !ok {
			schema["example"] = g.exampleForSchema(schema, map[string]bool{name: true})
		}
	}
}

func (g *schemaGenerator) exampleForSchema(schema map[string]any, seen map[string]bool) any {
	if example, ok := schema["example"]; ok {
		return example
	}
	if ref, ok := schema["$ref"].(string); ok {
		name := strings.TrimPrefix(ref, "#/components/schemas/")
		if seen[name] {
			return map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}
		}
		next := make(map[string]bool, len(seen)+1)
		for key, value := range seen {
			next[key] = value
		}
		next[name] = true
		if target, ok := g.components[name].(map[string]any); ok {
			return g.exampleForSchema(target, next)
		}
		return map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}
	}
	if allOf, ok := schema["allOf"].([]any); ok && len(allOf) > 0 {
		if first, ok := allOf[0].(map[string]any); ok {
			return g.exampleForSchema(first, seen)
		}
	}
	if anyOf, ok := schema["anyOf"].([]any); ok {
		for _, item := range anyOf {
			if typed, ok := item.(map[string]any); ok && typed["type"] != "null" {
				return g.exampleForSchema(typed, seen)
			}
		}
	}
	if values, _ := schema["enum"].([]any); len(values) > 0 {
		for _, preferred := range []string{"TENANT", "APPROVED", "ACTIVE", "FOR"} {
			for _, value := range values {
				if value == preferred {
					return value
				}
			}
		}
		return values[0]
	}
	switch schema["type"] {
	case "object":
		if properties, ok := schema["properties"].(map[string]any); ok && len(properties) > 0 {
			out := make(map[string]any, len(properties))
			for field, rawProperty := range properties {
				if property, ok := rawProperty.(map[string]any); ok {
					out[field] = g.exampleForSchema(property, seen)
				}
			}
			return out
		}
		if additional, ok := schema["additionalProperties"].(map[string]any); ok {
			return map[string]any{"cmiqi2top0006x0ko1234abcd": g.exampleForSchema(additional, seen)}
		}
		return map[string]any{"id": "cmiqi2top0006x0ko1234abcd"}
	case "array":
		if items, ok := schema["items"].(map[string]any); ok {
			return []any{g.exampleForSchema(items, seen)}
		}
		return []any{"cmiqi2top0006x0ko1234abcd"}
	case "integer":
		if schema["format"] == "int64" {
			return int64(2025)
		}
		return 3
	case "number":
		return 0.0423
	case "boolean":
		return true
	case "string":
		switch {
		case schema["format"] == "date-time":
			return "2025-01-15T10:30:00.000Z"
		case schema["format"] == "date":
			return "2025-01-01"
		case schema["pattern"] == decimalPattern:
			return "150.40"
		default:
			return "Lipowa 5/1"
		}
	default:
		if properties, ok := schema["properties"].(map[string]any); ok && len(properties) > 0 {
			schema["type"] = "object"
			return g.exampleForSchema(schema, seen)
		}
		return "Lipowa 5/1"
	}
}

// fieldDescription is the documentation sentence of a field: its `doc`
// tag, else the hand-written entry for this schema and field, else the
// shared entry for the JSON field name (fielddocs.go). The fallback is
// only a safety net for fields added without documentation.
func fieldDescription(field reflect.StructField, owner, jsonName string) string {
	if doc := field.Tag.Get("doc"); doc != "" {
		return doc
	}
	if doc := schemaFieldDocs[owner+"."+jsonName]; doc != "" {
		return doc
	}
	if doc := fieldDocs[jsonName]; doc != "" {
		return doc
	}
	return "Value returned by the API for this record; null or empty when the underlying data is absent."
}
