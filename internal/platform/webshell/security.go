package webshell

import (
	"net/http"
	"strings"
)

// SecurityConfig carries the environment the Content-Security-Policy depends on.
type SecurityConfig struct {
	TrackingOrigins string
	Development     bool
}

const hstsValue = "max-age=63072000; includeSubDomains; preload"

// staticSecurityHeaders are sent with every response.
var staticSecurityHeaders = [][2]string{
	{"X-Content-Type-Options", "nosniff"},
	{"X-Frame-Options", "DENY"},
	{"Referrer-Policy", "strict-origin-when-cross-origin"},
	{"Permissions-Policy", "camera=(), microphone=(), geolocation=()"},
}

// ContentSecurityPolicy builds the policy the proxy sends.
func ContentSecurityPolicy(cfg SecurityConfig) string {
	origins := ""
	if cfg.TrackingOrigins != "" {
		origins = " " + cfg.TrackingOrigins
	}
	unsafeEval := ""
	if cfg.Development {
		unsafeEval = " 'unsafe-eval'"
	}
	return strings.Join([]string{
		"default-src 'self'",
		"script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval' https://challenges.cloudflare.com" + unsafeEval + origins,
		"style-src 'self' 'unsafe-inline'",
		"img-src 'self' data: blob: https:",
		"font-src 'self'",
		"connect-src 'self' data: https://challenges.cloudflare.com" + origins,
		"frame-src 'self' https://challenges.cloudflare.com",
		"frame-ancestors 'none'",
		"base-uri 'self'",
		"form-action 'self'",
	}, "; ")
}

// applySecurityHeaders sets the headers every response carries: pages, API
// answers, redirects, errors and static files alike.
func applySecurityHeaders(header http.Header, csp string) {
	for _, pair := range staticSecurityHeaders {
		header.Set(pair[0], pair[1])
	}
	header.Set("Content-Security-Policy", csp)
	header.Set("Strict-Transport-Security", hstsValue)
}
