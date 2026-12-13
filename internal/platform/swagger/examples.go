package swagger

import (
	"fmt"
	"reflect"
	"strings"
)

// fieldExample picks an example from the `example` tag, the hand-written
// per-field example, or a realistic value shaped by the field name and
// type: Polish addresses, PLN decimal amounts, years, cuid2 ids.
func fieldExample(field reflect.StructField, schema map[string]any, owner, jsonName string) any {
	if example := field.Tag.Get("example"); example != "" {
		if parsed := parseExampleValue(example, schema); parsed != nil {
			return parsed
		}
		return example
	}
	if example, ok := schemaFieldExamples[owner+"."+jsonName]; ok {
		return example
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
	if example, ok := fieldExamples[jsonName]; ok {
		return example
	}
	lower := strings.ToLower(jsonName)
	switch {
	case strings.HasSuffix(lower, "id") || lower == "externalid":
		return "cmiqi2top0006x0ko1234abcd"
	case lower == "year" || strings.HasSuffix(lower, "year"):
		return 2025
	case schema["format"] == "date-time" || strings.HasSuffix(lower, "at") || strings.HasSuffix(lower, "date"):
		return "2025-01-15T10:30:00.000Z"
	case schema["format"] == "date":
		return "2025-01-01"
	case schema["pattern"] == decimalPattern:
		return "150.40"
	case schema["type"] == "boolean":
		return true
	case schema["type"] == "integer":
		if strings.Contains(lower, "percent") {
			return 62
		}
		switch lower {
		case "page":
			return 1
		case "limit":
			return 20
		case "total", "totalpages":
			return 42
		default:
			return 3
		}
	case schema["type"] == "number":
		if strings.Contains(lower, "percent") {
			return 62.5
		}
		return 0.0423
	case schema["type"] == "string":
		switch {
		case lower == "datefrom" || lower == "dateto" || lower == "startdate" || lower == "enddate" || lower == "periodfrom" || lower == "periodto" || lower == "issuedon":
			return "2025-01-01"
		case strings.Contains(lower, "password"):
			return "SekretneHaslo1!"
		case strings.Contains(lower, "email"):
			return "jan.kowalski@example.pl"
		case strings.Contains(lower, "address") || lower == "label":
			return "Lipowa 5/1"
		case lower == "building":
			return "Lipowa 5"
		case lower == "number":
			return "5/1"
		case strings.Contains(lower, "postalcode"):
			return "00-001"
		case strings.Contains(lower, "city"):
			return "Warszawa"
		case strings.Contains(lower, "filename"):
			return "rozliczenie-2025.pdf"
		case strings.Contains(lower, "name") || lower == "owner" || lower == "printedowner":
			return "Jan Kowalski"
		default:
			return "Lipowa 5/1"
		}
	case schema["type"] == "array":
		return nil
	default:
		return nil
	}
}

// parseExampleValue converts a string `example` tag to the schema type so
// Swagger shows 1 instead of "1" for integer fields.
func parseExampleValue(example string, schema map[string]any) any {
	switch schema["type"] {
	case "integer":
		var value int64
		if _, err := fmt.Sscan(example, &value); err == nil {
			return value
		}
	case "number":
		var value float64
		if _, err := fmt.Sscan(example, &value); err == nil {
			return value
		}
	case "boolean":
		return example == "true"
	}
	return nil
}
