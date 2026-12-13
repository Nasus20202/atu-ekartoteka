// Package auth holds the pure account rules: email identity, password and
// credential checks, callback URLs, verification tokens
// and the access predicates. It has no database and no HTTP server.
package auth

// UserRole is the role column of an account.
type UserRole string

// Roles of an account.
const (
	RoleAdmin  UserRole = "ADMIN"
	RoleTenant UserRole = "TENANT"
)

// AccountStatus is the approval state of an account.
type AccountStatus string

// Statuses of an account.
const (
	StatusPending  AccountStatus = "PENDING"
	StatusApproved AccountStatus = "APPROVED"
	StatusRejected AccountStatus = "REJECTED"
)

// Method is how an account signs in.
type Method string

// Sign-in methods.
const (
	MethodCredentials Method = "CREDENTIALS"
	MethodGoogle      Method = "GOOGLE"
)

// Access carries the fields the access predicates read. A nil *Access stands
// for a missing account.
type Access struct {
	Role   UserRole
	Status AccountStatus
}

// TurnstileConfig is what the browser needs to render the Turnstile widget.
type TurnstileConfig struct {
	SiteKey *string `json:"siteKey"`
	Enabled bool    `json:"enabled"`
}
