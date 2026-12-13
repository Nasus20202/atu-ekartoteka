package webshell

import (
	"net/http"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/weburl"
)

// What a user who must change the password is refused with on the API.
const (
	PasswordChangeRequiredMessage = "Password change required"
	PasswordChangeRequiredCode    = httpx.CodePasswordChange

	apiRoot = "/api"
)

// allowedPages stay reachable while a password change is forced.
var allowedPages = []string{changePasswordPath, loginPath, "/privacy"}

// allowedAPI are the endpoints that keep working while a password change is
// forced: probes and public configuration, the session, and what the allowed
// pages call (the change itself is a profile update followed by a session
// refresh). Every other API call is refused.
var allowedAPI = []string{
	"/api/health",          // probes carry whatever cookie the caller has
	"/api/config",          // Turnstile and Google switches of the login page
	"/api/tracking",        // the analytics snippet every page loads
	"/api/setup/check",     // first-admin check of the login page
	"/api/auth",            // session read and refresh, sign-in, sign-out
	"/api/account/me",      // the caller, read by the client-side guards
	"/api/account/profile", // PATCH: sets the new password
	"/api/privacy",         // content of the privacy page
}

func matchesAny(pathname string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if weburl.MatchesPrefix(pathname, prefix) {
			return true
		}
	}
	return false
}

// IsAllowedPath reports a page a user who must change their password may open.
func IsAllowedPath(pathname string) bool {
	return matchesAny(pathname, allowedPages)
}

// IsAPIPath reports a path of the JSON API.
func IsAPIPath(pathname string) bool {
	return weburl.MatchesPrefix(pathname, apiRoot)
}

func isPageRead(method, pathname string) bool {
	return (method == http.MethodGet || method == http.MethodHead) && !IsAPIPath(pathname)
}

type outcome int

const (
	pass outcome = iota
	redirectTo
	refuse
)

// passwordChangeDecision is the forced password change. The token's flag is
// only a hint: it redirects page reads to the change page and refuses API
// calls outside the allowlist with a JSON answer, never with a redirect to an
// HTML page. A signed-in user without the flag has nothing to do on the
// change page.
func passwordChangeDecision(identity httpx.Identity, signedIn bool, method, pathname string) (outcome, string) {
	if !signedIn {
		return pass, ""
	}
	pageRead := isPageRead(method, pathname)

	if !identity.MustChangePassword {
		if pageRead && weburl.MatchesPrefix(pathname, changePasswordPath) {
			return redirectTo, dashboardPath
		}
		return pass, ""
	}
	if pageRead {
		if IsAllowedPath(pathname) {
			return pass, ""
		}
		return redirectTo, changePasswordPath
	}
	if matchesAny(pathname, allowedAPI) {
		return pass, ""
	}
	return refuse, ""
}

// unauthenticatedTarget sends an anonymous visitor of a protected page to the
// login page, which opens the requested path (with its query) after the
// sign-in. Only page reads are redirected.
func unauthenticatedTarget(signedIn bool, method, pathname, search string) (string, bool) {
	if signedIn || (method != http.MethodGet && method != http.MethodHead) {
		return "", false
	}
	if isSwaggerPath(pathname) {
		// The documentation UI is a page for the browser: send anonymous
		// visitors to sign in and back to the UI itself.
		target := pathname
		if target == "/swagger" || target == "/swagger/" {
			target = swaggerUIPath
		}
		return weburl.LoginPathFor(target + search), true
	}
	if !weburl.IsProtectedPath(pathname) {
		return "", false
	}
	return weburl.LoginPathFor(pathname + search), true
}

// isSwaggerPath reports the documentation routes, which the canonical
// trailing-slash redirect must not rewrite.
func isSwaggerPath(pathname string) bool {
	return pathname == "/swagger" || strings.HasPrefix(pathname, "/swagger/")
}

// isFixedFile reports the files served by routes: they need no session.
func isFixedFile(r *http.Request) bool {
	isRead := r.Method == http.MethodGet || r.Method == http.MethodHead
	return isRead && (r.URL.Path == faviconPath || r.URL.Path == robotsPath)
}
