package httpx

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
)

// minGzipBody is the smallest response body worth compressing; smaller
// responses are sent as they are.
const minGzipBody = 1024

// Gzip compresses responses with gzip when the client negotiates it in
// Accept-Encoding. Install it outermost so it also wraps the page shell's
// static files. HEAD and Range requests pass through, so ServeFile keeps
// its range semantics.
func Gzip() gin.HandlerFunc {
	return gzip.Gzip(gzip.DefaultCompression,
		gzip.WithMinLength(minGzipBody),
		gzip.WithCustomShouldCompressFn(shouldCompress),
	)
}

func shouldCompress(c *gin.Context) bool {
	r := c.Request
	if r.Method == http.MethodHead || r.Header.Get("Range") != "" {
		return false
	}
	return acceptsGzip(r.Header.Values("Accept-Encoding"))
}

func acceptsGzip(values []string) bool {
	gzipQ, starQ := -1.0, -1.0
	for _, value := range values {
		for _, part := range strings.Split(value, ",") {
			name, params, _ := strings.Cut(part, ";")
			q := parseQ(params)
			switch strings.ToLower(strings.TrimSpace(name)) {
			case "gzip":
				gzipQ = q
			case "*":
				starQ = q
			}
		}
	}
	if gzipQ >= 0 {
		return gzipQ > 0
	}
	return starQ > 0
}

func parseQ(params string) float64 {
	for _, param := range strings.Split(params, ";") {
		key, value, found := strings.Cut(param, "=")
		if found && strings.TrimSpace(key) == "q" {
			q, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
			if err == nil {
				return q
			}
			return 0
		}
	}
	return 1
}
