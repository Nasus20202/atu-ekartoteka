// Package httpx is the HTTP edge: a router whose every route carries an
// access policy, JSON helpers, panic recovery and the server lifecycle.
package httpx

import (
	"context"
	"net/http"
)

// Messages of the old requireUser and requireAdmin guards.
const (
	AuthRequiredMessage = "You must be signed in"
	UnauthorizedMessage = "Forbidden"
)

// Identity is the caller as the session token names them. Roles and status
// are never part of it: they are read from the database on every check.
type Identity struct {
	UserID             string
	MustChangePassword bool
}

// Authenticator resolves the session of a request (the session cookie codec).
type Authenticator interface {
	Authenticate(r *http.Request) (Identity, bool)
}

// AdminChecker reports whether the user is an approved admin, read from the
// database on every request.
type AdminChecker interface {
	HasAdminAccess(ctx context.Context, userID string) (bool, error)
}

type access int

const (
	accessUnset access = iota
	accessPublic
	accessUser
	accessAdmin
)

// Policy says who may call a route. The zero value is not a policy: a route
// registered with it panics at start-up.
type Policy struct {
	access  access
	attempt string
}

// The access policies. Public carries no session requirement; User answers
// 401 to anonymous callers; Admin answers 401 to anonymous callers and 403 to
// anyone who is not an approved admin.
var (
	Public = Policy{access: accessPublic}
	User   = Policy{access: accessUser}
	Admin  = Policy{access: accessAdmin}
)

// Attempt makes an Admin policy log rejected requests with this message.
func (p Policy) Attempt(message string) Policy {
	p.attempt = message
	return p
}

// String names the policy in the route listing.
func (p Policy) String() string {
	switch p.access {
	case accessPublic:
		return "Public"
	case accessUser:
		return "User"
	case accessAdmin:
		return "Admin"
	default:
		return "Unset"
	}
}

// AnonymousAuthenticator treats every request as signed out. It stands in
// until the session codec is wired.
type AnonymousAuthenticator struct{}

// Authenticate implements Authenticator.
func (AnonymousAuthenticator) Authenticate(*http.Request) (Identity, bool) {
	return Identity{}, false
}

// DenyAdminChecker grants admin access to nobody. It stands in until the
// account store is wired.
type DenyAdminChecker struct{}

// HasAdminAccess implements AdminChecker.
func (DenyAdminChecker) HasAdminAccess(context.Context, string) (bool, error) {
	return false, nil
}
