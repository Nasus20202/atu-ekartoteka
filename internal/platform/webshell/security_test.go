package webshell_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
)

const referenceCSP = "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval' https://challenges.cloudflare.com; " +
	"style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https:; font-src 'self'; " +
	"connect-src 'self' data: https://challenges.cloudflare.com; frame-src 'self' https://challenges.cloudflare.com; " +
	"frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

func TestContentSecurityPolicy(t *testing.T) {
	t.Parallel()
	got := webshell.ContentSecurityPolicy(webshell.SecurityConfig{})
	assert.Equal(t, referenceCSP, got, "production policy:\n%s", got)

	tracked := webshell.ContentSecurityPolicy(webshell.SecurityConfig{TrackingOrigins: "https://a.example https://b.example", Development: true})
	want := "default-src 'self'; script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval' https://challenges.cloudflare.com 'unsafe-eval' https://a.example https://b.example; " +
		"style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https:; font-src 'self'; " +
		"connect-src 'self' data: https://challenges.cloudflare.com https://a.example https://b.example; frame-src 'self' https://challenges.cloudflare.com; " +
		"frame-ancestors 'none'; base-uri 'self'; form-action 'self'"
	assert.Equal(t, want, tracked, "development policy with tracking origins:\n%s", tracked)
}

// Every response carries every security header, redirects and static files
// included.
func TestSecurityHeaders(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	want := map[string]string{
		"X-Content-Type-Options":    "nosniff",
		"X-Frame-Options":           "DENY",
		"Referrer-Policy":           "strict-origin-when-cross-origin",
		"Permissions-Policy":        "camera=(), microphone=(), geolocation=()",
		"Content-Security-Policy":   referenceCSP,
		"Strict-Transport-Security": "max-age=63072000; includeSubDomains; preload",
	}
	targets := []struct {
		method, target, user string
		status               int
	}{
		{http.MethodGet, "/login", "", 200},
		{http.MethodGet, "/api/health", "", 200},
		{http.MethodPost, "/api/health", "", 405},
		{http.MethodGet, "/api/nope", "", 404},
		{http.MethodGet, "/api/admin/users", "", 401},
		{http.MethodGet, "/api/admin/users", "must", 403},
		{http.MethodGet, "/dashboard", "", 307},
		{http.MethodGet, "/login/", "", 308},
		{http.MethodGet, "/nope", "", 404},
		{http.MethodGet, "/robots.txt", "", 200},
		{http.MethodGet, "/favicon.ico", "", 200},
		{http.MethodGet, "/fonts/Geist-Bold.ttf", "", 200},
		{http.MethodGet, "/logo.png", "", 200},
		{http.MethodGet, "/assets/index-abc.js", "", 200},
		{http.MethodGet, "/assets/missing.js", "", 404},
		{http.MethodGet, "/nope.svg", "", 404},
		{http.MethodGet, "/dashboard/x.png", "", 307},
	}
	for _, c := range targets {
		response := request(server, c.method, c.target, c.user)
		assert.Equal(t, c.status, response.Code, "%s %s: status %d, want %d", c.method, c.target, response.Code, c.status)
		for name, value := range want {
			assert.Equal(t, value, response.Header().Get(name), "%s %s: %s = %q", c.method, c.target, name, response.Header().Get(name))
		}
	}

	got := request(server, http.MethodGet, "/login/", "").Header().Get("Refresh")
	assert.Equal(t, "0;url=/login", got, "trailing slash Refresh header: %q", got)
	got2 := request(server, http.MethodGet, "/dashboard", "").Header().Get("Content-Type")
	assert.Equal(t, "text/html; charset=utf-8", got2, "a redirect carries the standard HTML content type: %v", got2)
}
