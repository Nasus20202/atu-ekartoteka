package email

import (
	"net/mail"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	gomail "github.com/wneessen/go-mail"
)

func clearEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{"EMAIL_FROM", "EMAIL_FROM_NAME", "SMTP_HOST", "SMTP_PORT", "SMTP_SECURE", "SMTP_USER", "SMTP_PASS", "APP_ENV", "APP_URL"} {
		t.Setenv(name, "")
	}
}

func TestConfigDefaults(t *testing.T) {
	clearEnv(t)
	cfg := ConfigFromEnv()
	want := Config{From: "noreply@example.com", Port: 465, Secure: true}
	assert.Equal(t, want, cfg, "config = %+v, want %+v", cfg, want)
}

func TestEmptyHostMeansNotSending(t *testing.T) {
	clearEnv(t)
	assert.False(t, ConfigFromEnv().Enabled(), "enabled without SMTP_HOST")
	assert.Equal(t, "", ConfigFromEnv().Host, "a default host is set")
	t.Setenv("SMTP_HOST", "mail.example.com")
	assert.True(t, ConfigFromEnv().Enabled(), "disabled with SMTP_HOST")
}

func TestSecureSemantics(t *testing.T) {
	cases := map[string]bool{"": true, "false": false, "FALSE": false, "False": false, "true": true, "0": true, "no": true}
	for value, want := range cases {
		clearEnv(t)
		t.Setenv("SMTP_SECURE", value)
		got := ConfigFromEnv().Secure
		assert.Equal(t, want, got, "SMTP_SECURE=%q: secure = %v, want %v", value, got, want)
	}
}

func TestConfigReadsHostPortAndAuth(t *testing.T) {
	clearEnv(t)
	t.Setenv("SMTP_HOST", "mail.example.com")
	t.Setenv("SMTP_PORT", "587")
	t.Setenv("SMTP_USER", "u")
	t.Setenv("SMTP_PASS", "p")
	t.Setenv("EMAIL_FROM", "a@b.c")
	t.Setenv("EMAIL_FROM_NAME", "ATU")
	t.Setenv("APP_ENV", "production")
	want := Config{
		From: "a@b.c", FromName: "ATU", Host: "mail.example.com", Port: 587, Secure: true,
		User: "u", Pass: "p", VerifyCertificates: true,
	}
	got := ConfigFromEnv()
	assert.Equal(t, want, got, "config = %+v", got)
}

func TestParsePort(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{{"587", 587}, {" 25", 25}, {"25abc", 0}, {"abc", 0}, {"-5", -5}, {"+7", 7}, {"1e3", 0}}
	for _, c := range cases {
		got := parsePort(c.in)
		assert.Equal(t, c.want, got, "parsePort(%q) = %d, want %d", c.in, got, c.want)
	}
}

func TestPortFallsBackToTheModeDefault(t *testing.T) {
	assert.Equal(t, 465, (Config{Secure: true}).port(), "unexpected default ports")
	assert.Equal(t, 587, (Config{}).port(), "unexpected default ports")
	assert.Equal(t, 2525, (Config{Port: 2525}).port(), "unexpected default ports")
}

func TestAppURL(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	got := AppURL("/privacy")
	assert.Equal(t, "https://ekartoteka.example.com/privacy", got, "got %q", got)
	t.Setenv("APP_URL", "")
	got = AppURL("/login")
	assert.Equal(t, "http://localhost:3000/login", got, "got %q", got)
}

// TestFromFormatParsesBackToTheSameNameAndAddress checks the From header
// the transport builds (via go-mail) round-trips through a mail reader.
func TestFromFormatParsesBackToTheSameNameAndAddress(t *testing.T) {
	names := []string{
		"ATU Ekartoteka", `ATU "Ekartoteka" System`, `back\slash`, `trailing\`, `"`, `\"`,
		`a, b <c@d.e>`, "Wspólnota Zażółć", "Łukasz \"Zażółć\" \\", "semi;colon (paren)",
		strings.Repeat("Długa nazwa ", 12),
	}
	for _, name := range names {
		msg := gomail.NewMsg()
		err := msg.FromFormat(name, "noreply@example.com")
		if !assert.NoError(t, err, "name %q: FromFormat: %v", name, err) {
			continue
		}
		header := msg.GetFromString()
		if !assert.Len(t, header, 1, "name %q: From header = %v", name, header) {
			continue
		}
		parsed, err := parseFromHeader(header[0])
		if !assert.NoError(t, err, "name %q: header %q does not parse: %v", name, header[0], err) {
			continue
		}
		assert.Equal(t, name, parsed.Name, "name %q: parsed back as %q <%s>", name, parsed.Name, parsed.Address)
		assert.Equal(t, "noreply@example.com", parsed.Address, "name %q: parsed back as %q <%s>", name, parsed.Name, parsed.Address)
	}
}

// parseFromHeader reads the header as a mail reader does, unfolding it first.
func parseFromHeader(header string) (*mail.Address, error) {
	msg, err := mail.ReadMessage(strings.NewReader("From: " + header + "\r\n\r\n"))
	if err != nil {
		return nil, err
	}
	list, err := msg.Header.AddressList("From")
	if err != nil {
		return nil, err
	}
	return list[0], nil
}
