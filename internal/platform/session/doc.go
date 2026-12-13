// Package session keeps the signed-in account in one signed cookie.
//
// The session token is an HS256 JWT (lestrrat-go/jwx) carrying only the account
// ID, keyed with AUTH_SECRET. Role, status and the forced password change are
// read from the database by whoever needs them; tokens issued before the flag
// left the token still carry it, and it is ignored. Short-lived
// values that must stay confidential (the Google sign-in flow state) are
// sealed as JWE (lestrrat-go/jwx, AES-256-GCM) instead. The package has no HTTP endpoints and
// imports no other platform package.
package session
