package webshell

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// APINotFoundMessage answers a request for an API path that does not exist.
const APINotFoundMessage = "Not found"

// Serve answers what no route matched: an unknown API path, a guarded
// page or the not-found page. Static files were served by the middleware.
func (s *Shell) Serve(c *gin.Context) {
	if IsAPIPath(c.Request.URL.Path) {
		// An API client must not get the HTML shell for a mistyped path.
		httpx.WriteError(c, http.StatusNotFound, APINotFoundMessage)
		return
	}
	s.serve(c.Writer, c.Request)
}

func (s *Shell) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	route := s.routes.Match(r.URL.Path)
	if route == nil {
		s.serveShell(w, r, nil, http.StatusNotFound)
		return
	}
	if target, ok := s.pageRedirect(r, route); ok {
		redirect(w, r, http.StatusTemporaryRedirect, target)
		return
	}
	s.serveShell(w, r, route, http.StatusOK)
}

// Pattern returns "METHOD /pattern" of the page a request asks for, with the
// routes.json pattern ("GET /admin/apartments/:hoaId"), or "" for a path that
// is no page. Telemetry names the request's span with it.
func (s *Shell) Pattern(r *http.Request) string {
	route := s.routes.Match(r.URL.Path)
	if route == nil {
		return ""
	}
	return r.Method + " " + route.Pattern
}

// pageRedirect decides the redirect of a page request, so a caller who may not
// see the page gets one redirect instead of a shell that navigates away after
// loading. It runs the page's guard, then its fixed redirect (routes.json
// "redirect", e.g. /admin), then the default apartment of the settlements page
// (routes.json "defaultApartment"). A store failure panics and becomes a 500.
func (s *Shell) pageRedirect(r *http.Request, route *Route) (string, bool) {
	identity, signedIn := httpx.Session(r.Context())

	if target, ok := s.guardRedirect(r, route.Guard, identity, signedIn); ok {
		return target, true
	}
	if route.Redirect != "" {
		return route.Redirect, true
	}
	if route.DefaultApartment && signedIn {
		id, found, err := s.access.DefaultApartmentID(r.Context(), identity.UserID)
		must(err)
		if found {
			return strings.TrimSuffix(route.Pattern, "/") + "/" + id, true
		}
	}
	return "", false
}

func (s *Shell) guardRedirect(r *http.Request, guard Guard, identity httpx.Identity, signedIn bool) (string, bool) {
	// A page for any signed-in user is decided by the session alone, and an
	// anonymous visitor of one was already sent to the login.
	if guard == GuardPublic || guard == GuardUser {
		return "", false
	}
	if !signedIn {
		return loginPath, true
	}

	switch guard {
	case GuardRoot:
		account, found, err := s.access.FindAccount(r.Context(), identity.UserID)
		must(err)
		if found && account.Role == RoleAdmin {
			return adminHomePath, true
		}
		return dashboardPath, true
	case GuardAdmin:
		allowed, err := s.admins.HasAdminAccess(r.Context(), identity.UserID)
		must(err)
		return dashboardPath, !allowed
	case GuardApprovedTenant:
		account, found, err := s.access.FindAccount(r.Context(), identity.UserID)
		must(err)
		return dashboardPath, !found || account.Status != StatusApproved
	default:
		return "", false
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
