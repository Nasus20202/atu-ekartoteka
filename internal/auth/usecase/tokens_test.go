package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func (e *env) addCode(t *testing.T, userID, token string, expiresAt time.Time) {
	t.Helper()
	_, err := e.db.Writer().Exec(context.Background(),
		`INSERT INTO "EmailVerification" (id, "userId", code, "expiresAt", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4, $5, $5)`,
		"v-"+token, userID, auth.HashToken(token), expiresAt, e.now)
	if err != nil {
		t.Fatal(err)
	}
}

func TestVerifyEmail(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "good", e.now.Add(time.Hour))
	e.addCode(t, id, "old", e.now.Add(-time.Second))

	check := func(token, message string) {
		t.Helper()
		if r := e.VerifyEmail(ctx, token); r.OK || r.Code != sharedusecase.CodeInvalid || r.Message != message {
			t.Errorf("%q: %+v", token, r)
		}
	}
	check("", "Verification token is required")
	check("unknown", "Invalid verification token")
	check("old", "The verification token has expired. Request a new link.")
	if r := e.VerifyEmail(ctx, "good"); !r.OK {
		t.Fatalf("verify = %+v", r)
	}
	if verified := e.column(t, `SELECT "emailVerified" FROM "User" WHERE id = $1`, id); verified != true {
		t.Error("the user was not marked verified")
	}
	check("good", "This token has already been used")
	if got := e.metrics.String(); got != "verification success" {
		t.Errorf("metrics = %q", got)
	}
	e.assertLogsOmit(t, "unknown\"", "good\"")
}

func TestResendVerification(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "delivered", e.now.Add(time.Hour))

	if r := e.ResendVerification(ctx, "nobody"); r.Code != sharedusecase.CodeNotFound {
		t.Errorf("unknown user = %+v", r)
	}
	if r := e.ResendVerification(ctx, id); r.OK || r.Message != "Wait 5 min before resending" {
		t.Errorf("rate limit = %+v", r)
	}

	e.now = e.now.Add(6 * time.Minute)
	e.mail.fail = true
	if r := e.ResendVerification(ctx, id); r.OK || r.Message != "Failed to send the email" {
		t.Errorf("failed send = %+v", r)
	}
	if codes := e.column(t, `SELECT string_agg(id, ',') FROM "EmailVerification"`); codes != "v-delivered" {
		t.Errorf("after a failed send the codes are %v; only the delivered one must stay", codes)
	}

	e.mail.fail = false
	r := e.ResendVerification(ctx, id)
	if !r.OK || r.Data.Message != "Verification email has been sent again" {
		t.Fatalf("resend = %+v", r)
	}
	last := e.mail.sent[len(e.mail.sent)-1]
	if code := e.column(t, `SELECT code FROM "EmailVerification"`); code != auth.HashToken(last.token) {
		t.Error("the superseded code was kept or the new one is not the emailed token")
	}

	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET "emailVerified" = true WHERE id = $1`, id)
	if r := e.ResendVerification(ctx, id); r.Message != "Email is already verified" {
		t.Errorf("verified = %+v", r)
	}
}

func TestRequestPasswordReset(t *testing.T) {
	e := newEnv(t, true)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)

	if r := e.RequestPasswordReset(ctx, "u@example.com", ""); r.Message != "Invalid Turnstile confirmation" {
		t.Errorf("turnstile = %+v", r)
	}
	if r := e.RequestPasswordReset(ctx, "", "valid"); r.Message != "Email is required" {
		t.Errorf("no email = %+v", r)
	}
	for _, address := range []string{"nobody@example.com", "g@example.com"} {
		if r := e.RequestPasswordReset(ctx, address, "valid"); !r.OK || len(e.later) != 0 {
			t.Errorf("%s: %+v, scheduled %d", address, r, len(e.later))
		}
	}
	if r := e.RequestPasswordReset(ctx, " U@Example.com", "valid"); !r.OK {
		t.Fatalf("request = %+v", r)
	}
	if len(e.mail.sent) != 0 || len(e.later) != 1 {
		t.Fatal("the email must be sent after the response")
	}
	e.runLater()
	resets := e.mail.of("reset")
	if len(resets) != 1 || resets[0].to != "u@example.com" {
		t.Fatalf("reset emails = %+v", resets)
	}
	row := e.column(t, `SELECT token || ' ' || ("expiresAt" = $2) FROM "PasswordReset" WHERE "userId" = $1`, id, e.now.Add(time.Hour))
	if row != auth.HashToken(resets[0].token)+" true" {
		t.Errorf("stored = %v", row)
	}
	e.assertLogsOmit(t, "u@example.com", "nobody@example.com", resets[0].token)
}

func TestResetPassword(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	google := e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)
	insert := `INSERT INTO "PasswordReset" (id, "userId", token, "expiresAt", used, "updatedAt") VALUES ($1, $2, $3, $4, $5, now())`
	for _, row := range []struct {
		token, user string
		expires     time.Time
		used        bool
	}{{"good", id, e.now.Add(time.Hour), false}, {"late", id, e.now.Add(-time.Second), false}, {"used", id, e.now.Add(time.Hour), true}, {"goog", google, e.now.Add(time.Hour), false}} {
		if _, err := e.db.Writer().Exec(ctx, insert, "r-"+row.token, row.user, auth.HashToken(row.token), row.expires, row.used); err != nil {
			t.Fatal(err)
		}
	}
	check := func(in usecase.ResetPasswordInput, message string) {
		t.Helper()
		if r := e.ResetPassword(ctx, in); r.OK || r.Message != message {
			t.Errorf("%+v: %+v", in, r)
		}
	}
	const newPassword = "NewPassword1!"
	check(usecase.ResetPasswordInput{Password: newPassword}, "Token and password are required")
	check(usecase.ResetPasswordInput{Token: "good", Password: "1234567"}, auth.PasswordTooShortMessage)
	check(usecase.ResetPasswordInput{Token: "nope", Password: newPassword}, "Invalid or expired token")
	check(usecase.ResetPasswordInput{Token: "late", Password: newPassword}, "Token expired")
	check(usecase.ResetPasswordInput{Token: "used", Password: newPassword}, "Token has already been used")
	check(usecase.ResetPasswordInput{Token: "goog", Password: newPassword}, "A Google account cannot reset its password. Use Google sign-in.")

	if r := e.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "good", Password: "12345678"}); !r.OK {
		t.Fatalf("reset = %+v", r)
	}
	if _, ok, _ := e.Login(ctx, usecase.LoginInput{Email: "u@example.com", Password: "12345678"}); !ok {
		t.Error("the new password does not sign in")
	}
	check(usecase.ResetPasswordInput{Token: "good", Password: newPassword}, "Token has already been used")
	e.assertLogsOmit(t, "12345678", newPassword)
}

func TestCleanups(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "expired", e.now.Add(-time.Minute))
	e.addCode(t, id, "valid", e.now.Add(time.Minute))
	if err := e.CleanupExpiredVerifications(ctx); err != nil {
		t.Fatal(err)
	}
	if err := e.CleanupExpiredPasswordResets(ctx); err != nil {
		t.Fatal(err)
	}
	if left := e.column(t, `SELECT string_agg(id, ',') FROM "EmailVerification"`); left != "v-valid" {
		t.Errorf("left = %v", left)
	}
}
