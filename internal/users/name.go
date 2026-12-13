package users

import (
	"bytes"
	"encoding/json"
)

// InvalidNameMessage is the message of a name that is not a string.
const InvalidNameMessage = "Invalid name"

// IsNameInputValid accepts a name that is not sent (raw is empty), null and a string:
// the name is optional, but when the browser sends one it must be a string.
func IsNameInputValid(raw json.RawMessage) bool {
	trimmed := bytes.TrimSpace(raw)
	return len(trimmed) == 0 || string(trimmed) == "null" || trimmed[0] == '"'
}
