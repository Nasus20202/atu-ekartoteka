package webshell

import (
	"net/http"
	"strings"
)

const (
	robotsAllow = "User-Agent: *\nAllow: /\n"
	// apiDisallow keeps crawlers out of the JSON API, which routes.json does
	// not list.
	apiDisallow = "Disallow: /api/\n"
)

// robotsBody is the robots.txt answer: every path is allowed except the API
// and the first path segment of each route that a guard protects in
// routes.json, so a new guarded section is denied without a separate edit.
func robotsBody(routes Routes) string {
	var body strings.Builder
	body.WriteString(robotsAllow + apiDisallow)
	denied := map[string]bool{}
	for _, route := range routes {
		segments := splitPath(route.Pattern)
		if route.Guard == GuardPublic || len(segments) == 0 || denied[segments[0]] {
			continue
		}
		denied[segments[0]] = true
		body.WriteString("Disallow: /" + segments[0] + "\n")
	}
	body.WriteString("\n")

	return body.String()
}

func (s *Shell) serveRobots(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Cache-Control", cacheMustRevalidate)
	_, _ = w.Write([]byte(s.robots)) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter -- plain-text robots directives, not HTML
}
