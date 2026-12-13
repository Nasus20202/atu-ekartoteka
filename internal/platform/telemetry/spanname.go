package telemetry

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	dynamicSegmentPlaceholder = "/*"
	healthPath                = "/api/health"
	browserTelemetryPath      = "/api/telemetry"
	apiPrefix                 = "/api/"
)

var (
	uuidSegment    = regexp.MustCompile(`(?i)/[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}`)
	cuidSegment    = regexp.MustCompile(`(?i)/c[a-z0-9]{20,}`)
	numericSegment = regexp.MustCompile(`/\d+`)
)

// isUnder reports a path equal to prefix or below it.
func isUnder(urlPath, prefix string) bool {
	return urlPath == prefix || strings.HasPrefix(urlPath, prefix+"/")
}

// shouldIgnoreRequest is true for everything but the API: pages are the
// static shell and files are static, so only /api/ requests do work worth a
// span. The health probes (/api/health and below) and the browser's own
// telemetry posts (/api/telemetry) are skipped too. Only the
// path counts, so a query that mentions the probe is still traced.
func shouldIgnoreRequest(urlPath string) bool {
	if isUnder(urlPath, healthPath) || isUnder(urlPath, browserTelemetryPath) {
		return true
	}
	return !strings.HasPrefix(urlPath, apiPrefix)
}

// normalizeSpanPath drops the query string and replaces UUID, cuid and
// numeric segments with `/*`.
func normalizeSpanPath(requestURL string) string {
	path, _, _ := strings.Cut(requestURL, "?")
	path = uuidSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
	path = cuidSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
	return numericSegment.ReplaceAllString(path, dynamicSegmentPlaceholder)
}

// spanName is `METHOD /route` with the route Gin matched (a GET route also
// serves HEAD under its pattern), or the normalised path when none matched.
func spanName(c *gin.Context) string {
	method := c.Request.Method
	if route := c.FullPath(); route != "" {
		if method == http.MethodHead {
			method = http.MethodGet
		}
		return method + " " + route
	}
	return method + " " + normalizeSpanPath(c.Request.URL.RequestURI())
}
