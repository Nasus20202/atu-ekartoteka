// Package gateway talks to external services of the auth domain.
package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

const (
	// DefaultVerifyURL is the Cloudflare siteverify endpoint.
	DefaultVerifyURL = "https://challenges.cloudflare.com/turnstile/v0/siteverify"
	// DefaultTimeout bounds one verification; the original had none.
	DefaultTimeout = 30 * time.Second
)

// Config holds TURNSTILE_SITE_KEY, TURNSTILE_SECRET_KEY and
// TURNSTILE_VERIFY_URL. Client may be nil.
type Config struct {
	SiteKey   string
	SecretKey string
	VerifyURL string
	Client    *http.Client
}

// ConfigFromEnv reads the Turnstile variables through lookup (os.LookupEnv).
func ConfigFromEnv(lookup func(string) (string, bool)) Config {
	get := func(key string) string { v, _ := lookup(key); return v }
	return Config{
		SiteKey:   get("TURNSTILE_SITE_KEY"),
		SecretKey: get("TURNSTILE_SECRET_KEY"),
		VerifyURL: get("TURNSTILE_VERIFY_URL"),
	}
}

var errNullBody = errors.New("verification response is null")

// Turnstile verifies tokens with the Cloudflare Turnstile API.
type Turnstile struct {
	cfg    Config
	logger *zap.Logger
}

// NewTurnstile builds the gateway; a nil logger means a no-op logger.
func NewTurnstile(cfg Config, logger *zap.Logger) *Turnstile {
	if logger == nil {
		logger = zap.NewNop()
	}
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: DefaultTimeout}
	}
	return &Turnstile{cfg: cfg, logger: logger}
}

// Enabled reports whether Turnstile is configured: both keys are set.
func (t *Turnstile) Enabled() bool {
	return t.cfg.SiteKey != "" && t.cfg.SecretKey != ""
}

// Config is what the browser needs to render the widget.
func (t *Turnstile) Config() auth.TurnstileConfig {
	if !t.Enabled() {
		return auth.TurnstileConfig{}
	}
	key := t.cfg.SiteKey
	return auth.TurnstileConfig{SiteKey: &key, Enabled: true}
}

// Verify checks a token with the Turnstile API. It returns true when the token
// is valid or when Turnstile is disabled, and fails closed (false) on a
// missing token and on every error. An empty token is a missing one.
func (t *Turnstile) Verify(ctx context.Context, token string) bool {
	if !t.Enabled() {
		logging.FromContext(ctx, t.logger).Info("Turnstile is not configured; skipping verification")
		return true
	}
	if token == "" {
		logging.FromContext(ctx, t.logger).Warn("No turnstile token provided")
		return false
	}
	ok, err := t.siteverify(ctx, token)
	if err != nil {
		logging.FromContext(ctx, t.logger).Error("Error while verifying turnstile token", zap.Error(err))
		return false
	}
	return ok
}

func (t *Turnstile) siteverify(ctx context.Context, token string) (bool, error) {
	body := url.Values{"secret": {t.cfg.SecretKey}, "response": {token}}.Encode()
	verifyURL := t.cfg.VerifyURL
	if verifyURL == "" {
		verifyURL = DefaultVerifyURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, verifyURL, strings.NewReader(body))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := t.cfg.Client.Do(req)
	if err != nil {
		return false, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode < http.StatusOK || res.StatusCode >= http.StatusMultipleChoices {
		return false, fmt.Errorf("verification endpoint answered %d", res.StatusCode)
	}
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		return false, err
	}
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return false, errNullBody
	}
	// success must be a JSON boolean: 1 or "true" is a malformed answer,
	// not a pass.
	var parsed struct {
		Success    bool     `json:"success"`
		ErrorCodes []string `json:"error-codes"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return false, err
	}
	if parsed.Success {
		return true, nil
	}
	if len(parsed.ErrorCodes) > 0 {
		logging.FromContext(ctx, t.logger).Warn("Turnstile verification failed", zap.Any("errorCodes", parsed.ErrorCodes))
	} else {
		logging.FromContext(ctx, t.logger).Warn("Turnstile verification failed")
	}
	return false, nil
}
