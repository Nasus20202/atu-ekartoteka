package webshell

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

var repeatedSlashes = regexp.MustCompile(`/{2,}`)

// Middleware wraps every request, API included: it sets the security headers
// on every response, removes a trailing slash and applies the forced password
// change and the anonymous redirect. Only real static files skip the
// decisions.
func (s *Shell) Middleware(c *gin.Context) {
	w := c.Writer
	r := c.Request
	applySecurityHeaders(w.Header(), s.csp)

	if !IsAPIPath(r.URL.Path) && r.Method != http.MethodGet && r.Method != http.MethodHead {
		// Pages and static files are read-only; a mutation on a page path
		// must not be answered with the shell.
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		c.Abort()
		return
	}

	if r.URL.Path == faviconPath {
		serveFavicon(w)
		c.Abort()
		return
	}
	if r.URL.Path == robotsPath {
		s.serveRobots(w)
		c.Abort()
		return
	}

	pathname := r.URL.EscapedPath()
	if canonical, changed := canonicalPath(pathname); changed && !isSwaggerPath(pathname) {
		target := canonical + rawSearch(r)
		w.Header().Set("Refresh", "0;url="+target)
		redirect(w, r, http.StatusPermanentRedirect, target)
		c.Abort()
		return
	}
	// Only real static files skip the decisions below: the favicon and
	// robots.txt, the hashed assets and the files of the web root. A path
	// that merely looks like a file does not.
	if isFixedFile(r) {
		c.Next()
		return
	}
	if s.serveStatic(w, r) {
		c.Abort()
		return
	}

	identity, signedIn := httpx.Session(r.Context())
	mustChange := signedIn && s.mustChangePassword(r, identity.UserID)
	switch decision, target := passwordChangeDecision(mustChange, signedIn, r.Method, pathname); decision {
	case redirectTo:
		redirect(w, r, http.StatusTemporaryRedirect, target)
		c.Abort()
		return
	case refuse:
		httpx.WriteErrorCode(c, http.StatusForbidden, PasswordChangeRequiredMessage, PasswordChangeRequiredCode)
		c.Abort()
		return
	case pass:
	}
	if target, ok := unauthenticatedTarget(signedIn, r.Method, pathname, rawSearch(r)); ok {
		redirect(w, r, http.StatusTemporaryRedirect, target)
		c.Abort()
		return
	}
	c.Next()
}

// mustChangePassword reads the forced password change from the database, so
// an admin setting it takes effect on the next request of every session.
func (s *Shell) mustChangePassword(r *http.Request, userID string) bool {
	account, found, err := s.access.FindAccount(r.Context(), userID)
	must(err)
	return found && account.MustChangePassword
}

// canonicalPath removes repeated slashes and the trailing slash, which the
// answered with a permanent redirect.
func canonicalPath(pathname string) (string, bool) {
	canonical := repeatedSlashes.ReplaceAllString(pathname, "/")
	if len(canonical) > 1 {
		canonical = strings.TrimSuffix(canonical, "/")
	}
	return canonical, canonical != pathname
}

func rawSearch(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return ""
	}
	return "?" + r.URL.RawQuery
}

// redirect answers with a relative Location to the target.
func redirect(w http.ResponseWriter, r *http.Request, status int, target string) {
	http.Redirect(w, r, target, status)
}
