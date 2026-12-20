package email

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"fmt"
	stdmail "net/mail"
	"strings"
	"time"

	gomail "github.com/wneessen/go-mail"
)

// Timeouts are the defaults of nodemailer.
const (
	connectionTimeout = 2 * time.Minute
	implicitTLSPort   = 465
	submissionPort    = 587
)

func (c Config) port() int {
	if c.Port > 0 {
		return c.Port
	}
	if c.Secure {
		return implicitTLSPort
	}
	return submissionPort
}

func (c Config) tlsConfig() *tls.Config {
	return &tls.Config{
		ServerName:         c.Host,
		InsecureSkipVerify: !c.VerifyCertificates, //nolint:gosec // development only
		MinVersion:         tls.VersionTLS12,
	}
}

// client builds the go-mail SMTP client for this configuration: implicit TLS
// on secure ports, opportunistic STARTTLS otherwise, and opportunistic AUTH
// (PLAIN preferred, then LOGIN) when credentials are configured.
func (c Config) client() (*gomail.Client, error) {
	opts := []gomail.Option{
		gomail.WithPort(c.port()),
		gomail.WithTimeout(connectionTimeout),
		gomail.WithTLSConfig(c.tlsConfig()),
	}
	if c.Secure {
		opts = append(opts, gomail.WithSSL())
	} else {
		opts = append(opts, gomail.WithTLSPolicy(gomail.TLSOpportunistic))
	}
	if c.User != "" || c.Pass != "" {
		// Opportunistic selection with our preference (PLAIN, then
		// LOGIN): autodiscover refuses PLAIN on plaintext connections,
		// which local development servers use.
		opts = append(opts,
			gomail.WithOpportunisticSMTPAuth(gomail.SMTPAuthPlain, gomail.SMTPAuthLogin),
			gomail.WithUsername(c.User),
			gomail.WithPassword(c.Pass),
		)
	}
	return gomail.NewClient(c.Host, opts...)
}

func address(value string) (string, error) {
	parsed, err := stdmail.ParseAddress(value)
	if err != nil {
		return "", fmt.Errorf("invalid address: %w", err)
	}
	return parsed.Address, nil
}

func randomHex(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

// messageID leaves out the angle brackets, which go-mail adds.
func messageID(envelopeFrom string) string {
	domain := envelopeFrom[strings.LastIndex(envelopeFrom, "@")+1:]
	id := strings.Join([]string{randomHex(4), randomHex(2), randomHex(2), randomHex(2), randomHex(6)}, "-")
	return id + "@" + domain
}

// deliver sends one message through go-mail and returns its Message-ID.
func (c Config) deliver(ctx context.Context, msg Message, envelopeFrom string, now time.Time) (string, error) {
	client, err := c.client()
	if err != nil {
		return "", err
	}
	out := gomail.NewMsg()
	if c.FromName != "" {
		if err := out.FromFormat(c.FromName, c.From); err != nil {
			return "", fmt.Errorf("from: %w", err)
		}
	} else if err := out.From(c.From); err != nil {
		return "", fmt.Errorf("from: %w", err)
	}
	if err := out.EnvelopeFrom(envelopeFrom); err != nil {
		return "", fmt.Errorf("envelope from: %w", err)
	}
	if err := out.To(msg.To); err != nil {
		return "", fmt.Errorf("invalid address: %w", err)
	}
	out.Subject(msg.Subject)
	out.SetDateWithValue(now)
	id := messageID(envelopeFrom)
	out.SetMessageIDWithValue(id)
	if msg.Text != "" {
		out.SetBodyString(gomail.TypeTextPlain, msg.Text)
		out.AddAlternativeString(gomail.TypeTextHTML, msg.HTML)
	} else {
		out.SetBodyString(gomail.TypeTextHTML, msg.HTML)
	}
	if err := client.DialAndSendWithContext(ctx, out); err != nil {
		return "", err
	}
	return out.GetMessageID(), nil
}

// verify dials and handshakes (EHLO, STARTTLS and AUTH as configured), then
// hangs up, like the nodemailer verification did.
func (c Config) verify(ctx context.Context) error {
	client, err := c.client()
	if err != nil {
		return err
	}
	conn, err := client.DialToSMTPClientWithContext(ctx)
	if err != nil {
		return err
	}
	return client.CloseWithSMTPClient(conn)
}
