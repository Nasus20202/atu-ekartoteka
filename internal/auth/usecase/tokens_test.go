package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func (e *env) addCode(t *testing.T, userID, token string, expiresAt time.Time) {
	t.Helper()
	_, err := e.db.Writer().Exec(context.Background(),
		`INSERT INTO "EmailVerification" (id, "userId", code, "expiresAt", "createdAt", "updatedAt") VALUES ($1, $2, $3, $4, $5, $5)`,
		"v-"+token, userID, auth.HashToken(token), expiresAt, e.now)
	require.NoError(t, err)
}

func TestVerifyEmail(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "good", e.now.Add(time.Hour))
	e.addCode(t, id, "old", e.now.Add(-time.Second))

	check := func(token, message string) {
		t.Helper()
		r := e.VerifyEmail(ctx, token)
		assert.False(t, r.OK, "%q: %+v", token, r)
		assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "%q: %+v", token, r)
		assert.Equal(t, message, r.Message, "%q: %+v", token, r)
	}
	check("", "Verification token is required")
	check("unknown", "Invalid verification token")
	check("old", "The verification token has expired. Request a new link.")
	r := e.VerifyEmail(ctx, "good")
	require.True(t, r.OK, "verify = %+v", r)
	verified := e.column(t, `SELECT "emailVerified" FROM "User" WHERE id = $1`, id)
	assert.Equal(t, true, verified, "the user was not marked verified")
	check("good", "This token has already been used")
	got := e.metrics.String()
	assert.Equal(t, "verification success", got, "metrics = %q", got)
	e.assertLogsOmit(t, "unknown\"", "good\"")
}

func TestResendVerification(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "delivered", e.now.Add(time.Hour))

	r := e.ResendVerification(ctx, "nobody")
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "unknown user = %+v", r)
	r = e.ResendVerification(ctx, id)
	assert.False(t, r.OK, "rate limit = %+v", r)
	assert.Equal(t, "Wait 5 min before resending", r.Message, "rate limit = %+v", r)

	e.now = e.now.Add(6 * time.Minute)
	e.mail.fail = true
	r = e.ResendVerification(ctx, id)
	assert.False(t, r.OK, "failed send = %+v", r)
	assert.Equal(t, "Failed to send the email", r.Message, "failed send = %+v", r)
	codes := e.column(t, `SELECT string_agg(id, ',') FROM "EmailVerification"`)
	assert.Equal(t, "v-delivered", codes, "after a failed send the codes are %v; only the delivered one must stay", codes)

	e.mail.fail = false
	r = e.ResendVerification(ctx, id)
	require.True(t, r.OK, "resend = %+v", r)
	require.Equal(t, "Verification email has been sent again", r.Data.Message, "resend = %+v", r)
	last := e.mail.sent[len(e.mail.sent)-1]
	code := e.column(t, `SELECT code FROM "EmailVerification"`)
	assert.Equal(t, auth.HashToken(last.token), code, "the superseded code was kept or the new one is not the emailed token")

	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET "emailVerified" = true WHERE id = $1`, id)
	r = e.ResendVerification(ctx, id)
	assert.Equal(t, "Email is already verified", r.Message, "verified = %+v", r)
}

func TestRequestPasswordReset(t *testing.T) {
	t.Parallel()
	e := newEnv(t, true)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)

	r := e.RequestPasswordReset(ctx, "u@example.com", "")
	assert.Equal(t, "Invalid Turnstile confirmation", r.Message, "turnstile = %+v", r)
	r = e.RequestPasswordReset(ctx, "", "valid")
	assert.Equal(t, "Email is required", r.Message, "no email = %+v", r)
	for _, address := range []string{"nobody@example.com", "g@example.com"} {
		r := e.RequestPasswordReset(ctx, address, "valid")
		assert.True(t, r.OK, "%s: %+v, scheduled %d", address, r, len(e.later))
		assert.Empty(t, e.later, "%s: %+v, scheduled %d", address, r, len(e.later))
	}
	r = e.RequestPasswordReset(ctx, " U@Example.com", "valid")
	require.True(t, r.OK, "request = %+v", r)
	require.Empty(t, e.mail.sent, "the email must be sent after the response")
	require.Len(t, e.later, 1, "the email must be sent after the response")
	e.runLater()
	resets := e.mail.of("reset")
	require.Len(t, resets, 1, "reset emails = %+v", resets)
	require.Equal(t, "u@example.com", resets[0].to, "reset emails = %+v", resets)
	row := e.column(t, `SELECT token || ' ' || ("expiresAt" = $2) FROM "PasswordReset" WHERE "userId" = $1`, id, e.now.Add(time.Hour))
	assert.Equal(t, auth.HashToken(resets[0].token)+" true", row, "stored = %v", row)
	e.assertLogsOmit(t, "u@example.com", "nobody@example.com", resets[0].token)
}

func TestResetPassword(t *testing.T) {
	t.Parallel()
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
		_, err := e.db.Writer().Exec(ctx, insert, "r-"+row.token, row.user, auth.HashToken(row.token), row.expires, row.used)
		require.NoError(t, err)
	}
	check := func(in usecase.ResetPasswordInput, message string) {
		t.Helper()
		r := e.ResetPassword(ctx, in)
		assert.False(t, r.OK, "%+v: %+v", in, r)
		assert.Equal(t, message, r.Message, "%+v: %+v", in, r)
	}
	const newPassword = "NewPassword1!"
	check(usecase.ResetPasswordInput{Password: newPassword}, "Token and password are required")
	check(usecase.ResetPasswordInput{Token: "good", Password: "1234567"}, auth.PasswordTooShortMessage)
	check(usecase.ResetPasswordInput{Token: "nope", Password: newPassword}, "Invalid or expired token")
	check(usecase.ResetPasswordInput{Token: "late", Password: newPassword}, "Token expired")
	check(usecase.ResetPasswordInput{Token: "used", Password: newPassword}, "Token has already been used")
	check(usecase.ResetPasswordInput{Token: "goog", Password: newPassword}, "A Google account cannot reset its password. Use Google sign-in.")

	r := e.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "good", Password: "12345678"})
	require.True(t, r.OK, "reset = %+v", r)
	_, result, _ := e.Login(ctx, usecase.LoginInput{Email: "u@example.com", Password: "12345678"})
	assert.Equal(t, usecase.LoginSuccess, result, "the new password does not sign in")
	check(usecase.ResetPasswordInput{Token: "good", Password: newPassword}, "Token has already been used")
	e.assertLogsOmit(t, "12345678", newPassword)
}

func TestCleanups(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "expired", e.now.Add(-time.Minute))
	e.addCode(t, id, "valid", e.now.Add(time.Minute))
	err := e.CleanupExpiredVerifications(ctx)
	require.NoError(t, err)
	err = e.CleanupExpiredPasswordResets(ctx)
	require.NoError(t, err)
	left := e.column(t, `SELECT string_agg(id, ',') FROM "EmailVerification"`)
	assert.Equal(t, "v-valid", left, "left = %v", left)
}
