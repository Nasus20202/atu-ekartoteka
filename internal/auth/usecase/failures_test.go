package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

func cancelledCtx() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func TestTokenFlowsFailOnCancelledContext(t *testing.T) {
	e := newEnv(t, false)
	ctx, cancel := cancelledCtx()
	defer cancel()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "good", e.now.Add(time.Hour))

	if r := e.VerifyEmail(ctx, "good"); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != "Failed to verify the email" {
		t.Errorf("verify cancelled = %+v", r)
	}
	if r := e.ResendVerification(ctx, id); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("resend cancelled = %+v", r)
	}
	if r := e.RequestPasswordReset(ctx, "u@example.com", ""); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("request reset cancelled = %+v", r)
	}
	if r := e.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "good", Password: "NewPassword1!"}); r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("reset cancelled = %+v", r)
	}
	if err := e.CleanupExpiredVerifications(ctx); err == nil {
		t.Error("cleanup verifications cancelled must fail")
	}
	if err := e.CleanupExpiredPasswordResets(ctx); err == nil {
		t.Error("cleanup resets cancelled must fail")
	}
	if got := e.metrics.String(); got == "" {
		t.Error("failures must be recorded in metrics")
	} else {
		t.Logf("metrics: %s", got)
	}
}

func TestPasswordResetMailFailureIsLogged(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.mail.fail = true
	if r := e.RequestPasswordReset(ctx, "u@example.com", ""); !r.OK {
		t.Fatalf("request = %+v", r)
	}
	e.runLater()
	if len(e.mail.of("reset")) != 1 {
		t.Fatalf("reset attempts = %+v", e.mail.of("reset"))
	}
	if got := e.logs.String(); got == "" {
		t.Error("mail failure must be logged")
	}
}
