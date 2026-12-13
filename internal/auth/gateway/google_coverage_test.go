package gateway

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestGoogleEnabledAndDefaults(t *testing.T) {
	t.Parallel()
	assert.True(t, NewGoogle(GoogleConfig{ClientID: "id", ClientSecret: "secret"}, nil).Enabled(), "both fields set must be enabled")
	assert.False(t, NewGoogle(GoogleConfig{ClientID: "id"}, nil).Enabled(), "missing secret must be disabled")
	assert.False(t, NewGoogle(GoogleConfig{ClientSecret: "secret"}, nil).Enabled(), "missing client id must be disabled")
	google := NewGoogle(GoogleConfig{}, zap.NewNop())
	assert.Equal(t, defaultGoogleIssuer, google.issuer, "default issuer = %q", google.issuer)
	assert.NotNil(t, google.cfg.Client, "nil client must get a default")
	trailing := NewGoogle(GoogleConfig{IssuerURL: "https://issuer.example.com/"}, nil)
	assert.Equal(t, "https://issuer.example.com", trailing.issuer, "trailing slash issuer = %q", trailing.issuer)
}

func TestParseBoolClaimShapes(t *testing.T) {
	t.Parallel()
	got := parseBoolClaim(nil)
	assert.Nil(t, got, "empty = %v", got)
	got = parseBoolClaim(json.RawMessage{})
	assert.Nil(t, got, "zero-length = %v", got)
	got = parseBoolClaim(json.RawMessage(`true`))
	assert.NotNil(t, got, "true = %v", got)
	assert.True(t, *got, "true = %v", got)
	got = parseBoolClaim(json.RawMessage(`false`))
	assert.NotNil(t, got, "false = %v", got)
	assert.False(t, *got, "false = %v", got)
	got = parseBoolClaim(json.RawMessage(`"true"`))
	assert.NotNil(t, got, "string true = %v", got)
	assert.True(t, *got, "string true = %v", got)
	got = parseBoolClaim(json.RawMessage(`"false"`))
	assert.NotNil(t, got, "string false = %v", got)
	assert.False(t, *got, "string false = %v", got)
	// JSON null unmarshals into a bool without error, leaving false.
	got = parseBoolClaim(json.RawMessage(`null`))
	assert.NotNil(t, got, "null = %v, want a false pointer", got)
	assert.False(t, *got, "null = %v, want a false pointer", got)
	for _, raw := range []string{`"yes"`, `42`, `{}`} {
		got := parseBoolClaim(json.RawMessage(raw))
		assert.Nil(t, got, "%s = %v, want nil", raw, got)
	}
}

func TestGoogleDiscoveryFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	google := NewGoogle(GoogleConfig{
		ClientID: "id", ClientSecret: "secret", IssuerURL: "https://127.0.0.1:1",
	}, zap.NewNop())
	google.now = time.Now
	_, _, err := google.oauthConfig(ctx)
	require.Error(t, err, "unreachable issuer must fail discovery")
	_, err = google.AuthCodeURL(ctx, "state", "challenge", "nonce")
	require.Error(t, err, "AuthCodeURL must propagate the discovery failure")
	_, err = google.Exchange(ctx, "code", "verifier", "nonce")
	require.Error(t, err, "Exchange must propagate the discovery failure")
}
