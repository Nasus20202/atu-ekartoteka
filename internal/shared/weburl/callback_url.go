// Package weburl holds the pure URL rules shared by the page guards and the
// auth domain: callback targets after sign-in and form encoding. It reproduces
// the WHATWG URL parser for the paths this application accepts.
package weburl

import (
	"net/url"
	"strings"
)

const (
	// DefaultAfterLoginPath is opened when there is no valid callback.
	DefaultAfterLoginPath = "/dashboard"
	// CallbackURLParam is the query parameter that carries the target.
	CallbackURLParam = "callbackUrl"
	loginPath        = "/login"
)

// ProtectedPathPrefixes are the pages that need a session.
var ProtectedPathPrefixes = []string{"/dashboard", "/admin"}

var excludedTargetPrefixes = []string{loginPath, "/api", "/logout"}

// MatchesPrefix matches a path segment prefix, so "/login-x" is not "/login".
func MatchesPrefix(pathname, prefix string) bool {
	return pathname == prefix || strings.HasPrefix(pathname, prefix+"/")
}

// IsProtectedPath reports a page that needs a session.
func IsProtectedPath(pathname string) bool {
	for _, prefix := range ProtectedPathPrefixes {
		if MatchesPrefix(pathname, prefix) {
			return true
		}
	}
	return false
}

// SafeCallbackPath returns the path to open after signing in and whether the
// value is usable: not another origin, a protocol-relative or backslash trick,
// control characters, or a page that only leads back to the login. The
// normalised result is checked against the same rules, because removing dot
// segments can turn "/.//host" into the protocol-relative "//host".
func SafeCallbackPath(value string) (string, bool) {
	if !isLocalPath(value) {
		return "", false
	}
	pathname, search := parseSameOriginPath(value)
	result := pathname + search
	if !isLocalPath(result) {
		return "", false
	}
	for _, prefix := range excludedTargetPrefixes {
		if MatchesPrefix(pathname, prefix) {
			return "", false
		}
	}
	return result, true
}

// isLocalPath is the shape every callback target must have: one leading slash
// (so no other origin), no backslash and no control character.
func isLocalPath(value string) bool {
	if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") {
		return false
	}
	return !strings.ContainsFunc(value, func(r rune) bool { return r == '\\' || r < 0x20 })
}

// LoginPathFor is the login page that returns to path after signing in.
func LoginPathFor(path string) string {
	return loginPath + "?" + url.Values{CallbackURLParam: {path}}.Encode()
}
