package webshell

import (
	"html"
	"strings"
)

// Values of the root metadata and of publicPageMetadata.
const (
	AppName         = "ATU Ekartoteka"
	SiteDescription = "Ekartoteka ATU: naliczenia i wpłaty Twojego mieszkania w jednym miejscu."
	NotFoundTitle   = "Strona nie znaleziona"

	ogLocale       = "pl_PL"
	ogType         = "website"
	twitterCard    = "summary"
	robotsPrivate  = "noindex, nofollow"
	robotsPublic   = "index, follow"
	robotsNotFound = "noindex"

	// BrowserTelemetryMeta names the meta tag that tells the SPA where to
	// send its telemetry; the SPA reads the same name.
	BrowserTelemetryMeta = "browser-telemetry"
	browserTelemetryPath = "/api/telemetry"

	headStart = "<!--app-head:start-->"
	headEnd   = "<!--app-head:end-->"
)

// FormatDocumentTitle renders "<page> | ATU Ekartoteka".
func FormatDocumentTitle(pageTitle string) string {
	return pageTitle + " | " + AppName
}

type headWriter struct{ strings.Builder }

func (h *headWriter) title(text string) {
	h.WriteString("<title>" + html.EscapeString(text) + "</title>")
}

func (h *headWriter) meta(attribute, key, content string) {
	h.WriteString(`<meta ` + attribute + `="` + key + `" content="` + html.EscapeString(content) + `"/>`)
}

// renderHead writes the head tags of the route, in order.
// A nil route is the not-found page.
func renderHead(route *Route) string {
	var head headWriter
	if route == nil {
		head.meta("name", "robots", robotsNotFound)
		head.title(FormatDocumentTitle(NotFoundTitle))
		head.common(SiteDescription, robotsPrivate)
		return head.String()
	}

	title := AppName
	if route.Title != "" {
		title = FormatDocumentTitle(route.Title)
	}
	head.title(title)

	if route.Public == nil {
		head.common(SiteDescription, robotsPrivate)
		return head.String()
	}

	description := route.Public.Description
	head.common(description, robotsPublic)
	head.WriteString(`<link rel="canonical" href="` + html.EscapeString(route.Pattern) + `"/>`)
	head.meta("property", "og:title", title)
	head.meta("property", "og:description", description)
	head.meta("property", "og:site_name", AppName)
	head.meta("property", "og:locale", ogLocale)
	head.meta("property", "og:type", ogType)
	head.meta("name", "twitter:card", twitterCard)
	head.meta("name", "twitter:title", title)
	head.meta("name", "twitter:description", description)
	return head.String()
}

func (h *headWriter) common(description, robots string) {
	h.meta("name", "description", description)
	h.meta("name", "application-name", AppName)
	h.meta("name", "robots", robots)
}

// injectHead replaces the head region of the shell, markers included. A shell
// without the region is returned unchanged.
func injectHead(shell, head string) string {
	start := strings.Index(shell, headStart)
	if start < 0 {
		return shell
	}
	end := strings.Index(shell[start:], headEnd)
	if end < 0 {
		return shell
	}
	return shell[:start] + head + shell[start+end+len(headEnd):]
}

// browserTelemetryHead announces the telemetry endpoints when they forward.
func browserTelemetryHead(enabled bool) string {
	if !enabled {
		return ""
	}
	var head headWriter
	head.meta("name", BrowserTelemetryMeta, browserTelemetryPath)
	return head.String()
}
