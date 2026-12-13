package email

import (
	"bytes"
	"embed"
	"fmt"
	htmltemplate "html/template"
	"os"
	"strings"
	texttemplate "text/template" // nosemgrep: go.lang.security.audit.xss.import-text-template.import-text-template -- plain-text mail parts only; HTML parts use html/template

	"github.com/vanng822/go-premailer/premailer"
)

const (
	defaultAppURL = "http://localhost:3000"
	appURLEnv     = "APP_URL"
	pathPrivacy   = "/privacy"
	pathLogin     = "/login"
	tokenQuery    = "?token="
	brand         = "ATU Ekartoteka"
	loginLabel    = "Zaloguj się"
	layoutName    = "layout"
	htmlGlob      = "templates/*.html.tmpl"
	textGlob      = "templates/*.txt.tmpl"
	stylesFile    = "templates/email.css"
)

//go:embed templates/*
var templateFiles embed.FS

var (
	htmlTemplates = htmltemplate.Must(htmltemplate.ParseFS(templateFiles, htmlGlob))
	styles        = htmltemplate.CSS(mustReadFile(stylesFile)) //nolint:gosec // our own embedded stylesheet // nosemgrep: go.lang.security.audit.xss.template-html-does-not-escape.unsafe-template-type -- embedded stylesheet, no user input
	textTemplates = texttemplate.Must(texttemplate.ParseFS(templateFiles, textGlob))
)

func mustReadFile(name string) string {
	content, err := templateFiles.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(content)
}

// AppURL is the absolute URL of an application page for links in e-mails.
func AppURL(path string) string {
	base := os.Getenv(appURLEnv)
	if base == "" {
		base = defaultAppURL
	}
	return base + path
}

// button is a call to action: a link shown as a button, followed in HTML by
// its address for clients that do not show the button.
type button struct {
	URL   string
	Label string
}

// htmlFrame is the shared HTML layout around a rendered message body.
type htmlFrame struct {
	Title      string
	Preheader  string
	Brand      string
	PrivacyURL string
	Styles     htmltemplate.CSS
	Body       htmltemplate.HTML
}

// textFrame is the shared plain-text layout around a rendered message body.
type textFrame struct {
	Title      string
	Brand      string
	PrivacyURL string
	Body       string
}

// compose renders a message: the subject, and the HTML and plain-text parts
// of the named body template inside the shared layout. The same data feeds
// both parts, so they carry the same values.
func compose(subject, preheader, title, body string, data any) (Content, error) {
	html, err := renderHTML(preheader, title, body, data)
	if err != nil {
		return Content{}, err
	}
	plain, err := renderText(title, body, data)
	if err != nil {
		return Content{}, err
	}
	return Content{Subject: subject, HTML: html, Text: plain}, nil
}

func renderHTML(preheader, title, body string, data any) (string, error) {
	var content bytes.Buffer
	if err := htmlTemplates.ExecuteTemplate(&content, body, data); err != nil {
		return "", fmt.Errorf("render %s html: %w", body, err)
	}
	frame := htmlFrame{
		Title:      title,
		Preheader:  preheader,
		Brand:      brand,
		PrivacyURL: AppURL(pathPrivacy),
		Styles:     styles,
		Body:       htmltemplate.HTML(strings.TrimSpace(content.String())), //nolint:gosec // rendered by html/template // nosemgrep: go.lang.security.audit.xss.template-html-does-not-escape.unsafe-template-type -- body rendered by html/template above
	}
	var page bytes.Buffer
	if err := htmlTemplates.ExecuteTemplate(&page, layoutName, frame); err != nil {
		return "", fmt.Errorf("render %s layout: %w", body, err)
	}
	// Styles live once in templates/email.css; premailer inlines them
	// per element for email clients that ignore <style> blocks.
	inliner, err := premailer.NewPremailerFromString(page.String(), premailer.NewOptions())
	if err != nil {
		return "", fmt.Errorf("render %s inline styles: %w", body, err)
	}
	inlined, err := inliner.Transform()
	if err != nil {
		return "", fmt.Errorf("render %s inline styles: %w", body, err)
	}
	return inlined, nil
}

func renderText(title, body string, data any) (string, error) {
	var content bytes.Buffer
	if err := textTemplates.ExecuteTemplate(&content, body, data); err != nil {
		return "", fmt.Errorf("render %s text: %w", body, err)
	}
	frame := textFrame{
		Title:      title,
		Brand:      brand,
		PrivacyURL: AppURL(pathPrivacy),
		Body:       strings.TrimSpace(content.String()),
	}
	var page bytes.Buffer
	if err := textTemplates.ExecuteTemplate(&page, layoutName, frame); err != nil {
		return "", fmt.Errorf("render %s layout: %w", body, err)
	}
	return strings.TrimSpace(page.String()), nil
}
