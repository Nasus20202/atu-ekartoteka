// Package session keeps the signed-in account in one signed cookie.
//
// The session token is an HS256 JWT (lestrrat-go/jwx) carrying only the account
// ID and the forced-password-change flag, keyed with AUTH_SECRET. Roles and
// status are read from the database by whoever needs them. Short-lived
// values that must stay confidential (the Google sign-in flow state) are
// sealed as JWE (lestrrat-go/jwx, AES-256-GCM) instead. The package has no HTTP endpoints and
// imports no other platform package.
package session
