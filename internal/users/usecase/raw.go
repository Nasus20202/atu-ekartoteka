package usecase

import (
	"bytes"
	"encoding/json"
)

// rawString decodes a JSON string field; a field sent as another type is not
// a string.
func rawString(raw json.RawMessage) (string, bool) {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false
	}
	return value, true
}

// rawAbsent reports whether the JSON value is absent, null or an empty
// string: the three spellings of "not sent" for an optional field. Any
// other value (false, 0, a number) is present and must then be a valid
// string of the field's type, or the field is invalid.
func rawAbsent(raw json.RawMessage) bool {
	switch string(bytes.TrimSpace(raw)) {
	case "", "null", `""`:
		return true
	}
	return false
}

// rawArrayOfStrings decodes an array of strings; ok is false for any other
// JSON value, including null.
func rawArrayOfStrings(raw json.RawMessage) ([]string, bool) {
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil || values == nil {
		return nil, false
	}
	return values, true
}

// dedupeStrings keeps the first occurrence of every id, preserving the order.
func dedupeStrings(values []string) []string {
	seen := make(map[string]bool, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			out = append(out, value)
		}
	}
	return out
}
