package auth

// GoogleIdentity is what a verified Google ID token says about the person.
type GoogleIdentity struct {
	Email string
	// EmailVerified is nil when the token does not say.
	EmailVerified *bool
	Name          *string
}
