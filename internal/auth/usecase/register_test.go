package usecase_test

import (
	"context"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const password = "Password123!"

func TestRegisterTenant(t *testing.T) {
	e := newEnv(t, false)
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)

	r := e.Register(context.Background(), usecase.RegisterInput{Email: "  New@Example.com ", Password: password, Name: "Anna"})
	if !r.OK || !r.Data.RequiresVerification || r.Data.Identity.UserID == "" || r.Data.Identity.MustChangePassword {
		t.Fatalf("result = %+v", r)
	}
	row := e.column(t, `SELECT email || ' ' || role || ' ' || status || ' ' || "emailVerified" || ' ' || "authMethod" FROM "User" WHERE id = $1`, r.Data.Identity.UserID)
	if row != "new@example.com TENANT PENDING false CREDENTIALS" {
		t.Errorf("stored = %v", row)
	}
	hash := e.column(t, `SELECT password FROM "User" WHERE id = $1`, r.Data.Identity.UserID).(string)
	if !auth.ComparePassword(hash, password) {
		t.Error("the password is not a bcrypt hash of the input")
	}

	verifications := e.mail.of("verification")
	if len(verifications) != 1 || verifications[0].to != "new@example.com" || verifications[0].name != "Anna" {
		t.Fatalf("verification emails = %+v", verifications)
	}
	stored := e.column(t, `SELECT code FROM "EmailVerification" WHERE "userId" = $1`, r.Data.Identity.UserID)
	if stored != auth.HashToken(verifications[0].token) {
		t.Error("the stored code is not the hash of the emailed token")
	}
	notices := e.mail.of("admin")
	if len(notices) != 1 || notices[0].to != "admin@example.com" || notices[0].detail != "new@example.com 12 grudnia 2026 10:05" {
		t.Errorf("admin notices = %+v", notices)
	}
	if got := e.metrics.String(); got != "registration credentials success; login credentials success " {
		t.Errorf("metrics = %q", got)
	}
	e.assertLogsOmit(t, "new@example.com", verifications[0].token, password)
}

func TestRegisterWithoutNameAndWithFailingMail(t *testing.T) {
	e := newEnv(t, false)
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)
	e.mail.fail = true

	r := e.Register(context.Background(), usecase.RegisterInput{Email: "x@example.com", Password: password})
	if !r.OK {
		t.Fatalf("a failed email must not fail the registration: %+v", r)
	}
	if name := e.column(t, `SELECT name IS NULL FROM "User" WHERE id = $1`, r.Data.Identity.UserID); name != true {
		t.Error("a blank name was not stored as null")
	}
	if notices := e.mail.of("admin"); len(notices) != 1 || notices[0].name != "Brak imienia" {
		t.Errorf("admin notice = %+v", notices)
	}
	// The unsent code is removed, so the resend limit does not block a retry.
	if count := e.column(t, `SELECT count(*) FROM "EmailVerification"`); count != int64(0) {
		t.Errorf("%v unsent codes kept", count)
	}
}

func TestRegisterRefusals(t *testing.T) {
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
			if r.OK || r.Code != sharedusecase.CodeInvalid || r.Message != c.message {
				t.Errorf("result = %+v", r)
			}
			if count := e.column(t, `SELECT count(*) FROM "User"`); count != int64(1) {
				t.Errorf("%v accounts after a refusal", count)
			}
			if len(e.mail.sent) != 0 || strings.Contains(e.metrics.String(), "success") {
				t.Errorf("work done for a refusal: %+v %s", e.mail.sent, e.metrics)
			}
		})
	}
}

func TestRegisterWithValidTurnstile(t *testing.T) {
	e := newEnv(t, true)
	r := e.Register(context.Background(), usecase.RegisterInput{Email: "a@example.com", Password: password, TurnstileToken: "valid"})
	if !r.OK {
		t.Fatalf("result = %+v", r)
	}
}

func TestRegisterFirstAdmin(t *testing.T) {
	e := newEnv(t, false)
	r := e.Register(context.Background(), usecase.RegisterInput{Email: "boss@example.com", Password: password, IsFirstAdmin: true})
	if !r.OK || r.Data.RequiresVerification {
		t.Fatalf("result = %+v", r)
	}
	row := e.column(t, `SELECT role || ' ' || status || ' ' || "emailVerified" FROM "User" WHERE id = $1`, r.Data.Identity.UserID)
	if row != "ADMIN APPROVED true" {
		t.Errorf("stored = %v", row)
	}
	if len(e.mail.sent) != 0 {
		t.Errorf("the first admin got emails: %+v", e.mail.sent)
	}

	again := e.Register(context.Background(), usecase.RegisterInput{Email: "second@example.com", Password: password, IsFirstAdmin: true})
	if again.OK || again.Message != "An administrator already exists in the system" {
		t.Errorf("second bootstrap = %+v", again)
	}
}
