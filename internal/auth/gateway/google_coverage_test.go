package gateway

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestGoogleEnabledAndDefaults(t *testing.T) {
	if NewGoogle(GoogleConfig{ClientID: "id", ClientSecret: "secret"}, nil).Enabled() != true {
		t.Error("both fields set must be enabled")
	}
	if NewGoogle(GoogleConfig{ClientID: "id"}, nil).Enabled() {
		t.Error("missing secret must be disabled")
	}
	if NewGoogle(GoogleConfig{ClientSecret: "secret"}, nil).Enabled() {
		t.Error("missing client id must be disabled")
	}
	google := NewGoogle(GoogleConfig{}, zap.NewNop())
	if google.issuer != defaultGoogleIssuer {
		t.Errorf("default issuer = %q", google.issuer)
	}
	if google.cfg.Client == nil {
		t.Error("nil client must get a default")
	}
	trailing := NewGoogle(GoogleConfig{IssuerURL: "https://issuer.example.com/"}, nil)
	if trailing.issuer != "https://issuer.example.com" {
		t.Errorf("trailing slash issuer = %q", trailing.issuer)
	}
}

func TestParseBoolClaimShapes(t *testing.T) {
	if got := parseBoolClaim(nil); got != nil {
		t.Errorf("empty = %v", got)
	}
	if got := parseBoolClaim(json.RawMessage{}); got != nil {
		t.Errorf("zero-length = %v", got)
	}
	if got := parseBoolClaim(json.RawMessage(`true`)); got == nil || !*got {
		t.Errorf("true = %v", got)
	}
	if got := parseBoolClaim(json.RawMessage(`false`)); got == nil || *got {
		t.Errorf("false = %v", got)
	}
	if got := parseBoolClaim(json.RawMessage(`"true"`)); got == nil || !*got {
		t.Errorf("string true = %v", got)
	}
	if got := parseBoolClaim(json.RawMessage(`"false"`)); got == nil || *got {
		t.Errorf("string false = %v", got)
	}
	// JSON null unmarshals into a bool without error, leaving false.
	if got := parseBoolClaim(json.RawMessage(`null`)); got == nil || *got {
		t.Errorf("null = %v, want a false pointer", got)
	}
	for _, raw := range []string{`"yes"`, `42`, `{}`} {
		if got := parseBoolClaim(json.RawMessage(raw)); got != nil {
			t.Errorf("%s = %v, want nil", raw, *got)
		}
	}
}

func TestGoogleDiscoveryFailure(t *testing.T) {
	ctx := context.Background()
	google := NewGoogle(GoogleConfig{
		ClientID: "id", ClientSecret: "secret", IssuerURL: "https://127.0.0.1:1",
	}, zap.NewNop())
	google.now = time.Now
	if _, _, err := google.oauthConfig(ctx); err == nil {
		t.Error("unreachable issuer must fail discovery")
	}
	if _, err := google.AuthCodeURL(ctx, "state", "challenge", "nonce"); err == nil {
		t.Error("AuthCodeURL must propagate the discovery failure")
	}
	if _, err := google.Exchange(ctx, "code", "verifier", "nonce"); err == nil {
		t.Error("Exchange must propagate the discovery failure")
	}
}
