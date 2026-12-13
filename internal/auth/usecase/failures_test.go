package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"

	"github.com/stretchr/testify/assert"
)

func cancelledCtx() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx, cancel
}

func TestTokenFlowsFailOnCancelledContext(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx, cancel := cancelledCtx()
	defer cancel()
	id := e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.addCode(t, id, "good", e.now.Add(time.Hour))

	r := e.VerifyEmail(ctx, "good")
	assert.False(t, r.OK, "verify cancelled = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "verify cancelled = %+v", r)
	assert.Equal(t, "Failed to verify the email", r.Message, "verify cancelled = %+v", r)
	r2 := e.ResendVerification(ctx, id)
	assert.False(t, r2.OK, "resend cancelled = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "resend cancelled = %+v", r2)
	r = e.RequestPasswordReset(ctx, "u@example.com", "")
	assert.False(t, r.OK, "request reset cancelled = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "request reset cancelled = %+v", r)
	r = e.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "good", Password: "NewPassword1!"})
	assert.False(t, r.OK, "reset cancelled = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "reset cancelled = %+v", r)
	err := e.CleanupExpiredVerifications(ctx)
	assert.NotNil(t, err, "cleanup verifications cancelled must fail")
	err = e.CleanupExpiredPasswordResets(ctx)
	assert.NotNil(t, err, "cleanup resets cancelled must fail")
	got := e.metrics.String()
	assert.NotEmpty(t, got, "failures must be recorded in metrics")
	t.Logf("metrics: %s", got)
}

func TestPasswordResetMailFailureIsLogged(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	e.addUser(t, "u@example.com", password, "TENANT", "CREDENTIALS", false)
	e.mail.fail = true
	r := e.RequestPasswordReset(ctx, "u@example.com", "")
	require.True(t, r.OK, "request = %+v", r)
	e.runLater()
	require.Equal(t, 1, len(e.mail.of("reset")), "reset attempts = %+v", e.mail.of("reset"))
	got := e.logs.String()
	assert.NotEqual(t, "", got, "mail failure must be logged")
}
