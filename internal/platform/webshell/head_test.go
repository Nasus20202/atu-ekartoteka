package webshell_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
)

const (
	privateTail = `<meta name="description" content="Ekartoteka ATU: naliczenia i wpłaty Twojego mieszkania w jednym miejscu."/>` +
		`<meta name="application-name" content="ATU Ekartoteka"/><meta name="robots" content="noindex, nofollow"/>`
	loginDescription = "Zaloguj się do ekartoteki ATU i sprawdź naliczenia oraz wpłaty swojego mieszkania."
)

// The tags and their order are part of the page contract.
func TestHead(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	loginHead := `<title>Logowanie | ATU Ekartoteka</title>` +
		`<meta name="description" content="` + loginDescription + `"/>` +
		`<meta name="application-name" content="ATU Ekartoteka"/><meta name="robots" content="index, follow"/>` +
		`<link rel="canonical" href="/login"/>` +
		`<meta property="og:title" content="Logowanie | ATU Ekartoteka"/>` +
		`<meta property="og:description" content="` + loginDescription + `"/>` +
		`<meta property="og:site_name" content="ATU Ekartoteka"/><meta property="og:locale" content="pl_PL"/>` +
		`<meta property="og:type" content="website"/><meta name="twitter:card" content="summary"/>` +
		`<meta name="twitter:title" content="Logowanie | ATU Ekartoteka"/>` +
		`<meta name="twitter:description" content="` + loginDescription + `"/>`

	cases := []struct{ user, target, head string }{
		{"", "/login", loginHead},
		{"", "/reset-password", `<title>Ustaw nowe hasło | ATU Ekartoteka</title>` + privateTail},
		{"tenant", "/dashboard", `<title>ATU Ekartoteka</title>` + privateTail},
		{"tenant", "/dashboard/charges/abc", `<title>Naliczenia mieszkania | ATU Ekartoteka</title>` + privateTail},
		{"admin", "/admin/votings/v1/edit", `<title>Edycja głosowania | ATU Ekartoteka</title>` + privateTail},
		{"admin", "/admin/votings/new", `<title>Nowe głosowanie | ATU Ekartoteka</title>` + privateTail},
		{"", "/nope", `<meta name="robots" content="noindex"/><title>Strona nie znaleziona | ATU Ekartoteka</title>` + privateTail},
	}
	for _, c := range cases {
		response := request(server, http.MethodGet, c.target, c.user)
		want := strings.Replace(indexHTML, "<!--app-head:start-->\n<title>ATU Ekartoteka</title>\n<!--app-head:end-->", c.head, 1)
		assert.Equal(t, want, response.Body.String(), "%s:\n got %s\nwant %s", c.target, response.Body.String(), want)
		assert.Equal(t, "no-cache", response.Header().Get("Cache-Control"), "%s: headers %v", c.target, response.Header())
		assert.Equal(t, "text/html; charset=utf-8", response.Header().Get("Content-Type"), "%s: headers %v", c.target, response.Header())
	}
}

func TestPublicPagesHaveTheirOwnMetadata(t *testing.T) {
	t.Parallel()
	server := newServer(t, webshell.SecurityConfig{})
	pages := map[string][2]string{
		"/register":        {"Rejestracja", "Załóż konto w ekartotece ATU, aby przeglądać naliczenia i wpłaty swojego mieszkania."},
		"/forgot-password": {"Przywracanie hasła", "Odzyskaj dostęp do konta w ekartotece ATU."},
		"/privacy":         {"Polityka prywatności", "Polityka prywatności ekartoteki ATU: jakie dane przetwarzamy i w jakim celu."},
	}
	for target, meta := range pages {
		body := request(server, http.MethodGet, target, "").Body.String()
		for _, tag := range []string{
			`<title>` + meta[0] + ` | ATU Ekartoteka</title>`,
			`<meta name="description" content="` + meta[1] + `"/>`,
			`<meta name="robots" content="index, follow"/>`,
			`<link rel="canonical" href="` + target + `"/>`,
			`<meta property="og:description" content="` + meta[1] + `"/>`,
		} {
			assert.True(t, strings.Contains(body, tag), "%s lacks %s", target, tag)
		}
	}
}

func TestRouteTable(t *testing.T) {
	t.Parallel()
	routes := webshell.LoadRoutes()
	cases := map[string]string{
		"/dashboard/votings/confirm/abc": "/dashboard/votings/confirm/:token",
		"/dashboard/votings/abc":         "/dashboard/votings/:votingId",
		"/admin/votings/new":             "/admin/votings/new",
		"/admin/votings/abc":             "/admin/votings/:votingId",
		"/admin/users/management":        "/admin/users/management",
		"/dashboard/payments/a/2025":     "/dashboard/payments/:apartmentId/:year",
	}
	for path, pattern := range cases {
		route := routes.Match(path)
		assert.NotNil(t, route, "Match(%s) = %v, want %s", path, route, pattern)
		assert.Equal(t, pattern, route.Pattern, "Match(%s) = %v, want %s", path, route, pattern)
	}
	for _, path := range []string{"/dashboard/payments/a", "/admin/votings/a/b/c", "/Login", "/logout"} {
		route := routes.Match(path)
		assert.Nil(t, route, "Match(%s) = %v, want no route", path, route)
	}
	// A redirect behind the "user" guard would send a caller to a target page
	// that refuses them on a second hop.
	for _, route := range routes {
		if route.Redirect == "" {
			continue
		}
		target := routes.Match(route.Redirect)
		assert.NotNil(t, target, "%s: the redirect target must have the same guard", route.Pattern)
		assert.Equal(t, route.Guard, target.Guard, "%s: the redirect target must have the same guard", route.Pattern)
	}
}
