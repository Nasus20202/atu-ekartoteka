package email

import (
	"os"
	"strconv"
	"strings"
)

const (
	defaultFrom = "noreply@example.com"
	defaultPort = "465"

	envProduction  = "production"
	envDevelopment = "development"
)

// Config is the SMTP and sender configuration.
type Config struct {
	From     string
	FromName string
	// Host is the SMTP server; an empty host means nothing is sent.
	Host string
	Port int
	// Secure selects implicit TLS (true) or plain SMTP with opportunistic STARTTLS (false).
	Secure bool
	User   string
	Pass   string
	// VerifyCertificates is on in production only.
	VerifyCertificates bool
	// Development logs the text of skipped messages.
	Development bool
}

// Enabled tells whether messages are sent: only with an SMTP host.
func (c Config) Enabled() bool { return c.Host != "" }

// ConfigFromEnv reads the configuration with the SMTP defaults.
func ConfigFromEnv() Config {
	nodeEnv := os.Getenv("APP_ENV")
	return Config{
		From:               envOr("EMAIL_FROM", defaultFrom),
		FromName:           os.Getenv("EMAIL_FROM_NAME"),
		Host:               os.Getenv("SMTP_HOST"),
		Port:               parsePort(envOr("SMTP_PORT", defaultPort)),
		Secure:             strings.ToLower(os.Getenv("SMTP_SECURE")) != "false",
		User:               os.Getenv("SMTP_USER"),
		Pass:               os.Getenv("SMTP_PASS"),
		VerifyCertificates: nodeEnv == envProduction,
		Development:        nodeEnv == envDevelopment,
	}
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

// parsePort reads a plain decimal port; anything else gives 0, which then
// selects the default port of the connection mode.
func parsePort(value string) int {
	port, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return 0
	}
	return port
}
