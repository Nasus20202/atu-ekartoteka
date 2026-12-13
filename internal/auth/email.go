package auth

import "strings"

// NormalizeEmail is the canonical form of an account email: trimmed and
// lower-cased. Registration, login and password reset must agree on it.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
