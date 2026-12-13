package webshell

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

func TestPasswordChangeDecision(t *testing.T) {
	t.Parallel()
	must := httpx.Identity{UserID: "u", MustChangePassword: true}
	plain := httpx.Identity{UserID: "u"}
	anonymous := httpx.Identity{}
	get, post, patch := http.MethodGet, http.MethodPost, http.MethodPatch
	cases := []struct {
		name     string
		identity httpx.Identity
		signedIn bool
		method   string
		path     string
		want     outcome
		target   string
	}{
		{"flag is false", plain, true, get, "/dashboard", pass, ""},
		{"no session", anonymous, false, get, "/dashboard", pass, ""},
		{"no session on the API", anonymous, false, post, "/api/admin/import", pass, ""},
		{"flag is true", must, true, get, "/dashboard", redirectTo, "/change-password"},
		{"HEAD is a page read", must, true, http.MethodHead, "/dashboard", redirectTo, "/change-password"},
		{"change-password itself", must, true, get, "/change-password", pass, ""},
		{"login", must, true, get, "/login", pass, ""},
		{"privacy", must, true, get, "/privacy", pass, ""},
		{"privacy-anything", must, true, get, "/privacy-anything", redirectTo, "/change-password"},
		{"privacyx", must, true, get, "/privacyx/policy", redirectTo, "/change-password"},
		{"login-help is not allowlisted", must, true, get, "/login-help", redirectTo, "/change-password"},
		{"admin pages", must, true, get, "/admin/users", redirectTo, "/change-password"},
		{"unknown pages", must, true, get, "/nope", redirectTo, "/change-password"},
		// /logout was allowlisted although no such page exists.
		{"logout is not a page", must, true, get, "/logout", redirectTo, "/change-password"},
		{"change-password-old is not the page", plain, true, get, "/change-password-old", pass, ""},
		{"change-password without the flag", plain, true, get, "/change-password", redirectTo, "/dashboard"},
		{"change-password without a session", anonymous, false, get, "/change-password", pass, ""},

		// The API is never answered with a redirect to an HTML page.
		{"health probe", must, true, get, "/api/health", pass, ""},
		{"readiness probe", must, true, get, "/api/health/readiness", pass, ""},
		{"public configuration", must, true, get, "/api/config/turnstile", pass, ""},
		{"tracking snippet", must, true, get, "/api/tracking", pass, ""},
		{"setup check", must, true, get, "/api/setup/check", pass, ""},
		{"session read", must, true, get, "/api/auth/session", pass, ""},
		{"session refresh after the change", must, true, post, "/api/auth/session", pass, ""},
		{"sign-out", must, true, post, "/api/auth/signout", pass, ""},
		{"nested auth path", must, true, get, "/api/auth/callback/google", pass, ""},
		{"the caller", must, true, get, "/api/account/me", pass, ""},
		{"the password change", must, true, patch, "/api/account/profile", pass, ""},
		{"privacy policy content", must, true, get, "/api/privacy", pass, ""},
		{"api/authx is not allowlisted", must, true, get, "/api/authx/session", refuse, ""},
		{"tenant data", must, true, get, "/api/dashboard/summary", refuse, ""},
		{"admin data", must, true, get, "/api/admin/users", refuse, ""},
		{"admin mutation", must, true, post, "/api/admin/import", refuse, ""},
		{"other account endpoints", must, true, post, "/api/account/verification", refuse, ""},
		{"unknown API path", must, true, get, "/api/nope", refuse, ""},
		{"a mutation on a page path", must, true, post, "/register", refuse, ""},
		{"an API call without the flag", plain, true, get, "/api/admin/users", pass, ""},
		{"a post to the change page without the flag", plain, true, post, "/change-password", pass, ""},
	}
	for _, c := range cases {
		got, target := passwordChangeDecision(c.identity, c.signedIn, c.method, c.path)
		assert.Equal(t, c.want, got, "%s: got %v %q, want %v %q", c.name, got, target, c.want, c.target)
		assert.Equal(t, c.target, target, "%s: got %v %q, want %v %q", c.name, got, target, c.want, c.target)
	}
}

func TestUnauthenticatedTarget(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name                 string
		signedIn             bool
		method, path, search string
		want                 string
	}{
		{"requested path with its query", false, http.MethodGet, "/dashboard/votings/abc", "?tab=1", "/login?callbackUrl=%2Fdashboard%2Fvotings%2Fabc%3Ftab%3D1"},
		{"admin pages", false, http.MethodGet, "/admin/users", "", "/login?callbackUrl=%2Fadmin%2Fusers"},
		{"HEAD is a page read", false, http.MethodHead, "/dashboard", "", "/login?callbackUrl=%2Fdashboard"},
		{"root", false, http.MethodGet, "/", "", ""},
		{"login", false, http.MethodGet, "/login", "", ""},
		{"privacy", false, http.MethodGet, "/privacy", "", ""},
		{"register", false, http.MethodGet, "/register", "", ""},
		{"api", false, http.MethodGet, "/api/health", "", ""},
		{"a post answers with its own denial", false, http.MethodPost, "/dashboard", "", ""},
		{"signed-in user", true, http.MethodGet, "/dashboard", "", ""},
	}
	for _, c := range cases {
		got, _ := unauthenticatedTarget(c.signedIn, c.method, c.path, c.search)
		assert.Equal(t, c.want, got, "%s: got %q, want %q", c.name, got, c.want)
	}
}
