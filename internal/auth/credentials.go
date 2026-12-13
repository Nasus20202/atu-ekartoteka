package auth

import "unicode/utf8"

// English API messages; the SPA translates them for display (web/src/platform/api/error-messages.ts).
const (
	CredentialsRequiredMessage = "Email and password are required"
	InvalidEmailMessage        = "Invalid email format"
	EmailTakenMessage          = "A user with this email address already exists"
)

// ValidateCredentials returns the first validation error message, or "" when
// the credentials are valid. A missing value and an empty one are the same.
func ValidateCredentials(email, password string) string {
	if email == "" || password == "" {
		return CredentialsRequiredMessage
	}
	if !IsValidEmail(email) {
		return InvalidEmailMessage
	}
	if utf8.RuneCountInString(password) < MinPasswordLength {
		return PasswordTooShortMessage
	}
	return ""
}
