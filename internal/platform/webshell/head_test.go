package webshell_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
)

const (
	privateTail = `<meta name="description" content="Ekartoteka ATU: naliczenia i wpłaty Twojego mieszkania w jednym miejscu."/>` +
		`<meta name="application-name" content="ATU Ekartoteka"/><meta name="robots" content="noindex, nofollow"/>`
	loginDescription = "Zaloguj się do ekartoteki ATU i sprawdź naliczenia oraz wpłaty swojego mieszkania."
)

// The tags and their order are the ones the Next.js build rendered.
func TestHead(t *testing.T) {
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
		if response.Body.String() != want {
			t.Errorf("%s:\n got %s\nwant %s", c.target, response.Body.String(), want)
		}
		if response.Header().Get("Cache-Control") != "no-cache" || response.Header().Get("Content-Type") != "text/html; charset=utf-8" {
			t.Errorf("%s: headers %v", c.target, response.Header())
		}
	}
}

func TestPublicPagesHaveTheirOwnMetadata(t *testing.T) {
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
			if !strings.Contains(body, tag) {
				t.Errorf("%s lacks %s", target, tag)
			}
		}
	}
}

func TestRouteTable(t *testing.T) {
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
		if route := routes.Match(path); route == nil || route.Pattern != pattern {
			t.Errorf("Match(%s) = %v, want %s", path, route, pattern)
		}
	}
	for _, path := range []string{"/dashboard/payments/a", "/admin/votings/a/b/c", "/Login", "/logout"} {
		if route := routes.Match(path); route != nil {
			t.Errorf("Match(%s) = %s, want no route", path, route.Pattern)
		}
	}
	// A fixed redirect behind the "user" guard would send a caller the target
	// page refuses on a second hop (the old /admin did).
	for _, route := range routes {
		if route.Redirect == "" {
			continue
		}
		target := routes.Match(route.Redirect)
		if target == nil || target.Guard != route.Guard {
			t.Errorf("%s: the redirect target must have the same guard", route.Pattern)
		}
	}
}
