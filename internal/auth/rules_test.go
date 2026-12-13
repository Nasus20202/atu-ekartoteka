package auth_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/crypto/bcrypt"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

func TestNormalizeEmail(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, in, want string }{
		{"trims surrounding whitespace", "  jan@example.com  ", "jan@example.com"},
		{"lowercases", "Jan.Doe@Example.COM", "jan.doe@example.com"},
		{"already normal", "jan@example.com", "jan@example.com"},
		{"empty", "", ""},
		{"NBSP and line separator are trimmed", "\u00a0Jan@X.pl\u2028", "jan@x.pl"},
		{"NEL is trimmed", "\u0085a@x.pl", "a@x.pl"},
		{"Polish capitals", "ŁÓDŹ@ŻÓŁĆ.PL", "łódź@żółć.pl"},
		{"greek sigma lowercases simply", "ΟΔΥΣΣΕΥΣ@x.gr", "οδυσσευσ@x.gr"},
	}
	for _, c := range cases {
		got := auth.NormalizeEmail(c.in)
		assert.Equal(t, c.want, got, "%s: got %q, want %q", c.name, got, c.want)
	}
}

func TestValidateCredentials(t *testing.T) {
	t.Parallel()
	cases := []struct{ email, password, want string }{
		{"", "Secret123", auth.CredentialsRequiredMessage},
		{"a@b.pl", "", auth.CredentialsRequiredMessage},
		{"not-an-email", "Secret123", auth.InvalidEmailMessage},
		{"a@b.pl", "short", auth.PasswordTooShortMessage},
		{"a@b.pl", "Secret123", ""},
		{"a\u00a0b@c.pl", "Secret123", auth.InvalidEmailMessage},
		{"a@b.pl\n", "Secret123", auth.InvalidEmailMessage},
		{"a@b.pl", "😀😀😀", auth.PasswordTooShortMessage},
		{"a@b.pl", "😀😀😀😀", auth.PasswordTooShortMessage},
		{"a@b.pl", "ąęćłńóś", auth.PasswordTooShortMessage},
		{"a@b.pl", "ąęćłńóśź", ""},
	}
	for _, c := range cases {
		got := auth.ValidateCredentials(c.email, c.password)
		assert.Equal(t, c.want, got, "ValidateCredentials(%q, %q) = %q, want %q", c.email, c.password, got, c.want)
	}
	assert.Equal(t, "Password must be at least 8 characters long", auth.PasswordTooShortMessage, "message = %q", auth.PasswordTooShortMessage)
}

func TestAccessPredicates(t *testing.T) {
	t.Parallel()
	approvedAdmin := &auth.Access{Role: auth.RoleAdmin, Status: auth.StatusApproved}
	assert.True(t, auth.IsApprovedAccount(&auth.Access{Status: auth.StatusApproved}), "approved accounts must be accepted")
	assert.True(t, auth.IsApprovedAdmin(approvedAdmin), "approved accounts must be accepted")
	for _, status := range []auth.AccountStatus{auth.StatusPending, auth.StatusRejected, "UNKNOWN", ""} {
		assert.False(t, auth.IsApprovedAccount(&auth.Access{Status: status}), "status %q must be rejected", status)
		assert.False(t, auth.IsApprovedStatus(status), "status %q must be rejected", status)
		assert.False(t, auth.IsApprovedAdmin(&auth.Access{Role: auth.RoleAdmin, Status: status}), "status %q must be rejected", status)
	}
	assert.False(t, auth.IsApprovedAdmin(&auth.Access{Role: auth.RoleTenant, Status: auth.StatusApproved}), "a tenant is not an admin")
	assert.False(t, auth.IsApprovedAccount(nil), "a missing account must be rejected")
	assert.False(t, auth.IsApprovedAdmin(nil), "a missing account must be rejected")
	assert.False(t, auth.IsAdminRole(""), "a missing account must be rejected")
}

func TestVerificationTokens(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for range 100 {
		token, err := auth.GenerateSecureToken()
		require.NoError(t, err, "bad token %q: %v", token, err)
		require.Greater(t, len(token), 20, "bad token %q: %v", token, err)
		require.Empty(t, strings.Trim(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-"), "bad token %q: %v", token, err)
		seen[token] = true
	}
	assert.Len(t, seen, 100, "%d unique tokens of 100", len(seen))
	got := auth.HashToken("abc")
	assert.Equal(t, "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", got, "HashToken = %s", got)
	now := time.Now()
	d := auth.GetVerificationExpiration(now, 24).Sub(now)
	assert.GreaterOrEqual(t, d, 23*time.Hour, "expiration after %v", d)
	assert.LessOrEqual(t, d, 25*time.Hour, "expiration after %v", d)
	assert.True(t, auth.IsVerificationExpired(now.Add(-time.Second), now), "expiry check wrong")
	assert.False(t, auth.IsVerificationExpired(now.Add(time.Minute), now), "expiry check wrong")
	assert.False(t, auth.IsVerificationExpired(now, now), "expiry check wrong")
}

// Not parallel: it sets the package-level time.Local.
func TestVerificationExpirationFollowsWallClock(t *testing.T) {
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Skip("no tzdata")
	}
	old := time.Local
	time.Local = warsaw
	defer func() { time.Local = old }()
	start := time.Date(2026, 3, 28, 12, 0, 0, 0, warsaw)
	got := auth.GetVerificationExpiration(start, 24)
	assert.True(t, got.Equal(time.Date(2026, 3, 29, 12, 0, 0, 0, warsaw)), "got %v: setHours keeps the wall clock across the DST change", got)
}

func TestPasswordHashing(t *testing.T) {
	t.Parallel()
	hash, err := auth.HashPassword("Secret123")
	require.NoError(t, err, "hash = %q, %v", hash, err)
	assert.True(t, strings.HasPrefix(hash, "$2a$10$") || strings.HasPrefix(hash, "$2b$10$"), "hash = %q, %v", hash, err)
	assert.True(t, auth.ComparePassword(hash, "Secret123"), "compare wrong")
	assert.False(t, auth.ComparePassword(hash, "secret123"), "compare wrong")
	// A $2b$ hash as the previous Node bcrypt stack wrote it must verify.
	// Generated here (at MinCost) and rewritten to the $2b$ prefix so no
	// literal hash is committed; $2a$ and $2b$ differ only in the prefix
	// handling of the same algorithm for these inputs.
	nodeHash := func(password string) string {
		t.Helper()
		generated, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		require.NoError(t, err)
		return strings.Replace(string(generated), "$2a$", "$2b$", 1)
	}
	assert.True(t, auth.ComparePassword(nodeHash("Secret123"), "Secret123"), "a Node-written $2b$ hash did not verify")
	assert.True(t, auth.ComparePassword(nodeHash("zażółć gęślą jaźń"), "zażółć gęślą jaźń"), "a Node-written $2b$ hash of a Polish password did not verify")
	for _, bad := range []string{"", "garbage", "$2b$10$short"} {
		assert.False(t, auth.ComparePassword(bad, "x"), "malformed hash %q matched", bad)
	}
	long, err := auth.HashPassword(strings.Repeat("a", 80))
	require.NoError(t, err, "only the first 72 bytes count, as in Node bcrypt: %v", err)
	assert.True(t, auth.ComparePassword(long, strings.Repeat("a", 72)), "only the first 72 bytes count, as in Node bcrypt: %v", err)
}

func TestBurnPasswordComparison(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	auth.BurnPasswordComparison(zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&buf), zapcore.DebugLevel)), "anything")
	assert.Equal(t, 0, buf.Len(), "unexpected log: %s", buf.String())
	start := time.Now()
	auth.BurnPasswordComparison(nil, strings.Repeat("x", 100))
	assert.GreaterOrEqual(t, time.Since(start), time.Millisecond, "the comparison did no bcrypt work")
}
