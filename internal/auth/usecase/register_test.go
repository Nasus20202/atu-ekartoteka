package usecase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const password = "Password123!"

func TestRegisterTenant(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)

	r := e.Register(context.Background(), usecase.RegisterInput{Email: "  New@Example.com ", Password: password, Name: "Anna"})
	require.True(t, r.OK, "result = %+v", r)
	require.True(t, r.Data.RequiresVerification, "result = %+v", r)
	require.NotEqual(t, "", r.Data.Identity.UserID, "result = %+v", r)
	require.False(t, r.Data.Identity.MustChangePassword, "result = %+v", r)
	row := e.column(t, `SELECT email || ' ' || role || ' ' || status || ' ' || "emailVerified" || ' ' || "authMethod" FROM "User" WHERE id = $1`, r.Data.Identity.UserID)
	assert.Equal(t, "new@example.com TENANT PENDING false CREDENTIALS", row, "stored = %v", row)
	hash := e.column(t, `SELECT password FROM "User" WHERE id = $1`, r.Data.Identity.UserID).(string)
	assert.True(t, auth.ComparePassword(hash, password), "the password is not a bcrypt hash of the input")

	verifications := e.mail.of("verification")
	require.Equal(t, 1, len(verifications), "verification emails = %+v", verifications)
	require.Equal(t, "new@example.com", verifications[0].to, "verification emails = %+v", verifications)
	require.Equal(t, "Anna", verifications[0].name, "verification emails = %+v", verifications)
	stored := e.column(t, `SELECT code FROM "EmailVerification" WHERE "userId" = $1`, r.Data.Identity.UserID)
	assert.Equal(t, auth.HashToken(verifications[0].token), stored, "the stored code is not the hash of the emailed token")
	notices := e.mail.of("admin")
	assert.Equal(t, 1, len(notices), "admin notices = %+v", notices)
	assert.Equal(t, "admin@example.com", notices[0].to, "admin notices = %+v", notices)
	assert.Equal(t, "new@example.com 12 grudnia 2026 10:05", notices[0].detail, "admin notices = %+v", notices)
	got := e.metrics.String()
	assert.Equal(t, "registration credentials success; login credentials success ", got, "metrics = %q", got)
	e.assertLogsOmit(t, "new@example.com", verifications[0].token, password)
}

func TestRegisterWithoutNameAndWithFailingMail(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)
	e.mail.fail = true

	r := e.Register(context.Background(), usecase.RegisterInput{Email: "x@example.com", Password: password})
	require.True(t, r.OK, "a failed email must not fail the registration: %+v", r)
	name := e.column(t, `SELECT name IS NULL FROM "User" WHERE id = $1`, r.Data.Identity.UserID)
	assert.Equal(t, true, name, "a blank name was not stored as null")
	notices := e.mail.of("admin")
	assert.Equal(t, 1, len(notices), "admin notice = %+v", notices)
	assert.Equal(t, "Brak imienia", notices[0].name, "admin notice = %+v", notices)
	// The unsent code is removed, so the resend limit does not block a retry.
	count := e.column(t, `SELECT count(*) FROM "EmailVerification"`)
	assert.Equal(t, int64(0), count, "%v unsent codes kept", count)
}

func TestRegisterRefusals(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		turnstile bool
		in        usecase.RegisterInput
		message   string
	}{
		{"missing email", false, usecase.RegisterInput{Password: password}, auth.CredentialsRequiredMessage},
		{"malformed email", false, usecase.RegisterInput{Email: "a@b.c..d", Password: password}, auth.InvalidEmailMessage},
		{"short password", false, usecase.RegisterInput{Email: "a@example.com", Password: "short"}, auth.PasswordTooShortMessage},
		{"credentials before Turnstile", true, usecase.RegisterInput{Password: password}, auth.CredentialsRequiredMessage},
		{"failed Turnstile", true, usecase.RegisterInput{Email: "a@example.com", Password: password}, "Invalid Turnstile confirmation"},
		{"taken in another casing", false, usecase.RegisterInput{Email: "TAKEN@example.com", Password: password}, auth.EmailTakenMessage},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, c.turnstile)
			e.addUser(t, "taken@example.com", password, "TENANT", "CREDENTIALS", false)
			r := e.Register(context.Background(), c.in)
			assert.False(t, r.OK, "result = %+v", r)
			assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "result = %+v", r)
			assert.Equal(t, c.message, r.Message, "result = %+v", r)
			count := e.column(t, `SELECT count(*) FROM "User"`)
			assert.Equal(t, int64(1), count, "%v accounts after a refusal", count)
			assert.Equal(t, 0, len(e.mail.sent), "work done for a refusal: %+v %s", e.mail.sent, e.metrics)
			assert.False(t, strings.Contains(e.metrics.String(), "success"), "work done for a refusal: %+v %s", e.mail.sent, e.metrics)
		})
	}
}

func TestRegisterWithValidTurnstile(t *testing.T) {
	t.Parallel()
	e := newEnv(t, true)
	r := e.Register(context.Background(), usecase.RegisterInput{Email: "a@example.com", Password: password, TurnstileToken: "valid"})
	require.True(t, r.OK, "result = %+v", r)
}

func TestRegisterFirstAdmin(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	r := e.Register(context.Background(), usecase.RegisterInput{Email: "boss@example.com", Password: password, IsFirstAdmin: true})
	require.True(t, r.OK, "result = %+v", r)
	require.False(t, r.Data.RequiresVerification, "result = %+v", r)
	row := e.column(t, `SELECT role || ' ' || status || ' ' || "emailVerified" FROM "User" WHERE id = $1`, r.Data.Identity.UserID)
	assert.Equal(t, "ADMIN APPROVED true", row, "stored = %v", row)
	assert.Equal(t, 0, len(e.mail.sent), "the first admin got emails: %+v", e.mail.sent)

	again := e.Register(context.Background(), usecase.RegisterInput{Email: "second@example.com", Password: password, IsFirstAdmin: true})
	assert.False(t, again.OK, "second bootstrap = %+v", again)
	assert.Equal(t, "An administrator already exists in the system", again.Message, "second bootstrap = %+v", again)
}
