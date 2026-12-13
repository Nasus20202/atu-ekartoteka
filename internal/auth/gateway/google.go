package gateway

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"go.uber.org/zap"
	"golang.org/x/oauth2"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

const (
	defaultGoogleIssuer = "https://accounts.google.com"
	googleTimeout       = 30 * time.Second
	metadataLifetime    = time.Hour
	clockSkew           = time.Minute
	idTokenAlgorithm    = "RS256"
)

var errInvalidIDToken = errors.New("invalid id token")

// GoogleConfig is the OAuth client registered at Google.
type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	// IssuerURL replaces Google (the E2E mock); empty means Google.
	IssuerURL string
	// RedirectURL is <AUTH_URL>/api/auth/callback/google.
	RedirectURL string
	Client      *http.Client
}

// Google is an OpenID Connect client for Google sign-in, built on
// golang.org/x/oauth2 (code exchange with PKCE) and coreos/go-oidc
// (discovery, JWKS verification). The extra claim checks the library
// does not make (nonce, azp, issued-in-the-future, a present e-mail)
// stay here.
type Google struct {
	cfg    GoogleConfig
	issuer string
	logger *zap.Logger
	now    func() time.Time

	mu         sync.Mutex
	provider   *oidc.Provider
	providerAt time.Time
}

// NewGoogle builds the client; a nil logger means a no-op logger.
func NewGoogle(cfg GoogleConfig, logger *zap.Logger) *Google {
	if cfg.Client == nil {
		cfg.Client = &http.Client{Timeout: googleTimeout}
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	issuer := strings.TrimSuffix(cfg.IssuerURL, "/")
	if issuer == "" {
		issuer = defaultGoogleIssuer
	}
	return &Google{cfg: cfg, issuer: issuer, logger: logger, now: time.Now}
}

// Enabled reports whether the client is configured.
func (g *Google) Enabled() bool {
	return g.cfg.ClientID != "" && g.cfg.ClientSecret != ""
}

func (g *Google) httpContext(ctx context.Context) context.Context {
	return oidc.ClientContext(ctx, g.cfg.Client)
}

// oauthConfig returns the cached provider (discovery document, refreshed
// hourly) and the oauth2 config built from its endpoints.
func (g *Google) oauthConfig(ctx context.Context) (*oidc.Provider, *oauth2.Config, error) {
	g.mu.Lock()
	cached, fetchedAt := g.provider, g.providerAt
	g.mu.Unlock()
	if cached != nil && g.now().Sub(fetchedAt) < metadataLifetime {
		return cached, g.configFor(cached), nil
	}
	provider, err := oidc.NewProvider(g.httpContext(ctx), g.issuer)
	if err != nil {
		return nil, nil, fmt.Errorf("discovery: %w", err)
	}
	g.mu.Lock()
	g.provider, g.providerAt = provider, g.now()
	g.mu.Unlock()
	return provider, g.configFor(provider), nil
}

func (g *Google) configFor(provider *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     g.cfg.ClientID,
		ClientSecret: g.cfg.ClientSecret,
		RedirectURL:  g.cfg.RedirectURL,
		Endpoint:     provider.Endpoint(),
		Scopes:       []string{"openid", "email", "profile"},
	}
}

// AuthCodeURL is the address that starts the sign-in at Google, with PKCE
// (S256) and a nonce.
func (g *Google) AuthCodeURL(ctx context.Context, state, codeChallenge, nonce string) (string, error) {
	_, config, err := g.oauthConfig(ctx)
	if err != nil {
		return "", err
	}
	return config.AuthCodeURL(state,
		oauth2.SetAuthURLParam("code_challenge", codeChallenge),
		oauth2.SetAuthURLParam("code_challenge_method", "S256"),
		oauth2.SetAuthURLParam("nonce", nonce),
	), nil
}

// Exchange trades the authorization code for an ID token and returns the
// identity it carries once the token is verified.
func (g *Google) Exchange(ctx context.Context, code, codeVerifier, nonce string) (auth.GoogleIdentity, error) {
	provider, config, err := g.oauthConfig(ctx)
	if err != nil {
		return auth.GoogleIdentity{}, err
	}
	token, err := config.Exchange(g.withHTTPClient(ctx), code,
		oauth2.SetAuthURLParam("code_verifier", codeVerifier))
	if err != nil {
		return auth.GoogleIdentity{}, fmt.Errorf("token exchange: %w", err)
	}
	rawIDToken, _ := token.Extra("id_token").(string)
	if rawIDToken == "" {
		return auth.GoogleIdentity{}, errors.New("token exchange: no id_token")
	}
	return g.verifyIDToken(ctx, provider, rawIDToken, nonce)
}

// withHTTPClient scopes the configured HTTP client to ctx for oauth2's
// token call (it reads the client from oauth2's context key).
func (g *Google) withHTTPClient(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, g.cfg.Client)
}

type idTokenClaims struct {
	Email         string          `json:"email"`
	Name          string          `json:"name"`
	EmailVerified json.RawMessage `json:"email_verified"`
	Nonce         string          `json:"nonce"`
	Azp           string          `json:"azp"`
	IssuedAt      int64           `json:"iat"`
}

func (g *Google) verifyIDToken(ctx context.Context, provider *oidc.Provider, rawToken, nonce string) (auth.GoogleIdentity, error) {
	verifier := provider.VerifierContext(g.httpContext(ctx), &oidc.Config{
		ClientID:             g.cfg.ClientID,
		SupportedSigningAlgs: []string{idTokenAlgorithm},
		Now:                  g.now,
	})
	token, err := verifier.Verify(ctx, rawToken)
	if err != nil {
		return auth.GoogleIdentity{}, fmt.Errorf("%w: %w", errInvalidIDToken, err)
	}
	var claims idTokenClaims
	if err := token.Claims(&claims); err != nil {
		return auth.GoogleIdentity{}, fmt.Errorf("%w: claims", errInvalidIDToken)
	}
	now := g.now()
	switch {
	case len(token.Audience) > 1 && claims.Azp != g.cfg.ClientID:
		return auth.GoogleIdentity{}, fmt.Errorf("%w: authorized party", errInvalidIDToken)
	case claims.IssuedAt > 0 && time.Unix(claims.IssuedAt, 0).After(now.Add(clockSkew)):
		return auth.GoogleIdentity{}, fmt.Errorf("%w: issued in the future", errInvalidIDToken)
	case nonce == "" || subtle.ConstantTimeCompare([]byte(claims.Nonce), []byte(nonce)) != 1:
		return auth.GoogleIdentity{}, fmt.Errorf("%w: nonce", errInvalidIDToken)
	case claims.Email == "":
		return auth.GoogleIdentity{}, fmt.Errorf("%w: no email", errInvalidIDToken)
	}
	identity := auth.GoogleIdentity{Email: claims.Email}
	if claims.Name != "" {
		name := claims.Name
		identity.Name = &name
	}
	if verified := parseBoolClaim(claims.EmailVerified); verified != nil {
		identity.EmailVerified = verified
	}
	return identity, nil
}

// parseBoolClaim reads an email_verified claim sent either as a JSON
// boolean or as the strings "true"/"false".
func parseBoolClaim(raw json.RawMessage) *bool {
	if len(raw) == 0 {
		return nil
	}
	var value bool
	if json.Unmarshal(raw, &value) == nil {
		return &value
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		switch text {
		case "true":
			value = true
			return &value
		case "false":
			value = false
			return &value
		}
	}
	return nil
}
