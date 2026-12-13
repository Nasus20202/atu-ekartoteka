package weburl_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/weburl"
)

func TestSafeCallbackPath(t *testing.T) {
	t.Parallel()
	keep := [][2]string{
		{"/dashboard/votings/abc", "/dashboard/votings/abc"},
		{"/admin/votings?status=ACTIVE", "/admin/votings?status=ACTIVE"},
		{"/dashboard#section", "/dashboard"},
		{"/a/%2e%2E/b", "/b"},
		{"/a/./b/../c", "/a/c"},
		{"/é?é#é", "/%C3%A9?%C3%A9"},
		{"/a^b`c{d}|e", "/a%5Eb%60c%7Bd%7D|e"},
		{"/dashboard ", "/dashboard"},
		{"/a/..", "/"},
		{"/a/%2e", "/a/"},
		{"/😀", "/%F0%9F%98%80"},
		{"/a\u007f", "/a%7F"},
		{"/a?b=c'd\"e", "/a?b=c%27d%22e"},
		{"/dashboard/a b?q=x y", "/dashboard/a%20b?q=x%20y"},
		{"/dashboard/../admin", "/admin"},
		{"/a b ", "/a%20b"},
	}
	for _, c := range keep {
		got, ok := weburl.SafeCallbackPath(c[0])
		assert.True(t, ok, "weburl.SafeCallbackPath(%q) = %q,%v, want %q", c[0], got, ok, c[1])
		assert.Equal(t, c[1], got, "weburl.SafeCallbackPath(%q) = %q,%v, want %q", c[0], got, ok, c[1])
	}
	rejected := []string{
		"", "dashboard", "https://evil.example/dashboard", "//evil.example", "/\\evil.example",
		"/dashboard\n/x", "javascript:alert(1)", "/login", "/login?callbackUrl=%2Fdashboard",
		"/api/auth/signout", "/lo/../login", "/dashboard/../login", "/a/%2e%2e/login", "/logout", "/api",
	}
	for _, v := range rejected {
		got, ok := weburl.SafeCallbackPath(v)
		assert.False(t, ok, "weburl.SafeCallbackPath(%q) = %q, want rejection", v, got)
	}
}

// The old normaliser turned these into protocol-relative targets ("//host"),
// which a browser opens as another origin.
func TestSafeCallbackPathRejectsNormalisedProtocolRelative(t *testing.T) {
	t.Parallel()
	for _, v := range []string{"/.//evil.example", "/a/..//evil.example", "/..//evil.example", "/%2e//evil.example", "/.//login", "/.//", "/a/%2e%2e//x"} {
		got, ok := weburl.SafeCallbackPath(v)
		assert.False(t, ok, "SafeCallbackPath(%q) = %q, want a rejection", v, got)
	}
	got, ok := weburl.SafeCallbackPath("/a//b")
	assert.True(t, ok, "an inner double slash is still a local path: %q %v", got, ok)
	assert.Equal(t, "/a//b", got, "an inner double slash is still a local path: %q %v", got, ok)
}

func TestIsProtectedPath(t *testing.T) {
	t.Parallel()
	for _, p := range []string{"/dashboard", "/dashboard/votings", "/admin", "/admin/users"} {
		assert.True(t, weburl.IsProtectedPath(p), "%s should be protected", p)
	}
	for _, p := range []string{"/", "/login", "/privacy", "/dashboardx", "/administrator"} {
		assert.False(t, weburl.IsProtectedPath(p), "%s should be public", p)
	}
}

func TestLoginPathFor(t *testing.T) {
	t.Parallel()
	got := weburl.LoginPathFor("/dashboard/votings?a=1&b=2")
	want := "/login?callbackUrl=%2Fdashboard%2Fvotings%3Fa%3D1%26b%3D2"
	assert.Equal(t, want, got, "got %q, want %q", got, want)
	got, want = weburl.LoginPathFor("/a b+c~"), "/login?callbackUrl=%2Fa+b%2Bc~"
	assert.Equal(t, want, got, "got %q, want %q", got, want)
}

func TestMatchesPrefix(t *testing.T) {
	t.Parallel()
	assert.True(t, weburl.MatchesPrefix("/login", "/login"), "prefix matching must follow path segments")
	assert.True(t, weburl.MatchesPrefix("/login/x", "/login"), "prefix matching must follow path segments")
	assert.False(t, weburl.MatchesPrefix("/login-x", "/login"), "prefix matching must follow path segments")
}
