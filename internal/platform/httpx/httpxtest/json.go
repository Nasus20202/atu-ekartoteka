// Package httpxtest holds assertions for HTTP responses in tests.
package httpxtest

import (
	"encoding/json"
	"reflect"
)

// JSONEqual reports whether two JSON documents decode to the same value, so
// a test checks the content and not its formatting. A document that is not
// JSON must match byte for byte.
func JSONEqual(got, want string) bool {
	var gotValue, wantValue any
	if json.Unmarshal([]byte(got), &gotValue) != nil || json.Unmarshal([]byte(want), &wantValue) != nil {
		return got == want
	}
	return reflect.DeepEqual(gotValue, wantValue)
}
