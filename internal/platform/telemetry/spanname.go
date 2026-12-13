package telemetry

import (
	"net/http"
	"path"
	"regexp"
	"strings"
)

const (
	dynamicSegmentPlaceholder = "/*"
	healthPath                = "/api/health"
	apiPrefix                 = "/api/"
)

var (
	uuidSegment    = regexp.MustCompile(`(?i)/[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`)
	cuidSegment    = regexp.MustCompile(`(?i)/c[a-z0-9]{20,}`)
	numericSegment = regexp.MustCompile(`/\d+`)
)

// shouldIgnoreRequest is true for the health probes (/api/health and the
// paths below it) and for files outside the API: anything whose last segment
// has an extension, which covers the bundles, fonts, favicon and robots.txt
// as well as scanners probing for /.env or credentials files. Pages and API
// calls have none. Only the path counts, so a query that mentions the probe
// (/login?callbackUrl=/api/health) is still traced.
func shouldIgnoreRequest(urlPath string) bool {
	if urlPath == healthPath || strings.HasPrefix(urlPath, healthPath+"/") {
		return true
	}
	return !strings.HasPrefix(urlPath, apiPrefix) && path.Ext(urlPath) != ""
}

// normalizeSpanPath drops the query string and replaces UUID, cuid and
// numeric segments with `/*`.
func normalizeSpanPath(requestURL string) string {
	path, _, _ := strings.Cut(requestURL, "?")
	path = uuidSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
	path = cuidSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
	return numericSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
}

// routeOf returns the path part of a route pattern ("GET /login" -> "/login").
func routeOf(pattern string) string {
	if index := strings.IndexByte(pattern, '/'); index >= 0 {
		return pattern[index:]
	}
	return ""
}

// isCatchAll reports a pattern that matches more than one page: the SPA shell
// fallback ("/" or a trailing "{name...}" wildcard). Naming spans after it
// would give every page the same name.
func isCatchAll(route string) bool {
	return route == "/" || strings.HasSuffix(route, "...}") || strings.HasSuffix(route, "/")
}

// spanName is `METHOD /route` with the matched pattern, or the normalised path
// when no specific pattern matched (before routing, or the SPA fallback).
func spanName(_ string, r *http.Request) string {
	if route := routeOf(r.Pattern); route != "" && !isCatchAll(route) {
		return r.Method + " " + route
	}
	return r.Method + " " + normalizeSpanPath(r.URL.RequestURI())
}

func tracedRequest(r *http.Request) bool {
	return !shouldIgnoreRequest(r.URL.Path)
}
