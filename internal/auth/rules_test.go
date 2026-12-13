package auth_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/crypto/bcrypt"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
)

func TestNormalizeEmail(t *testing.T) {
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
		if got := auth.NormalizeEmail(c.in); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestValidateCredentials(t *testing.T) {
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
		if got := auth.ValidateCredentials(c.email, c.password); got != c.want {
			t.Errorf("ValidateCredentials(%q, %q) = %q, want %q", c.email, c.password, got, c.want)
		}
	}
	if auth.PasswordTooShortMessage != "Password must be at least 8 characters long" {
		t.Errorf("message = %q", auth.PasswordTooShortMessage)
	}
}

func TestAccessPredicates(t *testing.T) {
	approvedAdmin := &auth.Access{Role: auth.RoleAdmin, Status: auth.StatusApproved}
	if !auth.IsApprovedAccount(&auth.Access{Status: auth.StatusApproved}) || !auth.IsApprovedAdmin(approvedAdmin) {
		t.Error("approved accounts must be accepted")
	}
	for _, status := range []auth.AccountStatus{auth.StatusPending, auth.StatusRejected, "UNKNOWN", ""} {
		if auth.IsApprovedAccount(&auth.Access{Status: status}) || auth.IsApprovedStatus(status) ||
			auth.IsApprovedAdmin(&auth.Access{Role: auth.RoleAdmin, Status: status}) {
			t.Errorf("status %q must be rejected", status)
		}
	}
	if auth.IsApprovedAdmin(&auth.Access{Role: auth.RoleTenant, Status: auth.StatusApproved}) {
		t.Error("a tenant is not an admin")
	}
	if auth.IsApprovedAccount(nil) || auth.IsApprovedAdmin(nil) || auth.IsAdminRole("") {
		t.Error("a missing account must be rejected")
	}
}

func TestVerificationTokens(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		token, err := auth.GenerateSecureToken()
		if err != nil || len(token) <= 20 || strings.Trim(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-") != "" {
			t.Fatalf("bad token %q: %v", token, err)
		}
		seen[token] = true
	}
	if len(seen) != 100 {
		t.Errorf("%d unique tokens of 100", len(seen))
	}
	if got := auth.HashToken("abc"); got != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Errorf("HashToken = %s", got)
	}
	now := time.Now()
	if d := auth.GetVerificationExpiration(now, 24).Sub(now); d < 23*time.Hour || d > 25*time.Hour {
		t.Errorf("expiration after %v", d)
	}
	if !auth.IsVerificationExpired(now.Add(-time.Second), now) || auth.IsVerificationExpired(now.Add(time.Minute), now) ||
		auth.IsVerificationExpired(now, now) {
		t.Error("expiry check wrong")
	}
}

func TestVerificationExpirationFollowsWallClock(t *testing.T) {
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Skip("no tzdata")
	}
	old := time.Local
	time.Local = warsaw
	defer func() { time.Local = old }()
	start := time.Date(2026, 3, 28, 12, 0, 0, 0, warsaw)
	if got := auth.GetVerificationExpiration(start, 24); !got.Equal(time.Date(2026, 3, 29, 12, 0, 0, 0, warsaw)) {
		t.Errorf("got %v: setHours keeps the wall clock across the DST change", got)
	}
}

func TestPasswordHashing(t *testing.T) {
	hash, err := auth.HashPassword("Secret123")
	if err != nil || !strings.HasPrefix(hash, "$2a$10$") && !strings.HasPrefix(hash, "$2b$10$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	if !auth.ComparePassword(hash, "Secret123") || auth.ComparePassword(hash, "secret123") {
		t.Error("compare wrong")
	}
	// A $2b$ hash as the previous Node bcrypt stack wrote it must verify.
	// Generated here (at MinCost) and rewritten to the $2b$ prefix so no
	// literal hash is committed; $2a$ and $2b$ differ only in the prefix
	// handling of the same algorithm for these inputs.
	nodeHash := func(password string) string {
		t.Helper()
		generated, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Replace(string(generated), "$2a$", "$2b$", 1)
	}
	if !auth.ComparePassword(nodeHash("Secret123"), "Secret123") {
		t.Error("a Node-written $2b$ hash did not verify")
	}
	if !auth.ComparePassword(nodeHash("zażółć gęślą jaźń"), "zażółć gęślą jaźń") {
		t.Error("a Node-written $2b$ hash of a Polish password did not verify")
	}
	for _, bad := range []string{"", "garbage", "$2b$10$short"} {
		if auth.ComparePassword(bad, "x") {
			t.Errorf("malformed hash %q matched", bad)
		}
	}
	long, err := auth.HashPassword(strings.Repeat("a", 80))
	if err != nil || !auth.ComparePassword(long, strings.Repeat("a", 72)) {
		t.Errorf("only the first 72 bytes count, as in Node bcrypt: %v", err)
	}
}

func TestBurnPasswordComparison(t *testing.T) {
	var buf bytes.Buffer
	auth.BurnPasswordComparison(zap.New(zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&buf), zapcore.DebugLevel)), "anything")
	if buf.Len() != 0 {
		t.Errorf("unexpected log: %s", buf.String())
	}
	start := time.Now()
	auth.BurnPasswordComparison(nil, strings.Repeat("x", 100))
	if time.Since(start) < time.Millisecond {
		t.Error("the comparison did no bcrypt work")
	}
}
