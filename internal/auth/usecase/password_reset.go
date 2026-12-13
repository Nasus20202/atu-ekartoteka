package usecase

import (
	"context"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

const (
	emailRequiredMessage       = "Email is required"
	requestFailedMessage       = "Failed to process the request"
	resetFieldsRequiredMessage = "Token and password are required"
	resetInvalidTokenMessage   = "Invalid or expired token" //nolint:gosec // G101: a user message, not a credential
	resetTokenExpiredMessage   = "Token expired"
	resetTokenUsedMessage      = "Token has already been used"
	googleResetMessage         = "A Google account cannot reset its password. Use Google sign-in."
	resetFailedMessage         = "Failed to reset the password"

	resetTokenTTL = time.Hour
)

// RequestPasswordReset emails a reset link when the account exists. It
// succeeds either way, so the answer never reveals whether an email is
// registered; the email itself is sent after the response.
func (s *Service) RequestPasswordReset(ctx context.Context, email, turnstileToken string) usecase.Result[*Nothing] {
	logger := s.Logger(moduleForgotReset)
	if !s.Turnstile.Verify(ctx, turnstileToken) {
		logging.FromContext(ctx, logger).Warn("Forgot password failed: invalid Turnstile token")
		return usecase.Invalid[*Nothing](turnstileFailedMessage)
	}
	if email == "" {
		return usecase.Invalid[*Nothing](emailRequiredMessage)
	}
	failed := func(err error) usecase.Result[*Nothing] {
		logging.FromContext(ctx, logger).Error("Error processing password reset request", zap.Error(err))
		return usecase.Failed[*Nothing](requestFailedMessage)
	}

	user, err := s.Users.FindByEmail(ctx, auth.NormalizeEmail(email))
	if err != nil {
		return failed(err)
	}
	if user == nil {
		logging.FromContext(ctx, logger).Warn("Password reset requested for non-existent user")
		return usecase.Ok[*Nothing](nil)
	}
	if user.AuthMethod != nil && *user.AuthMethod == users.AuthGoogle {
		logging.FromContext(ctx, logger).Warn("Password reset requested for OAuth user", zap.Any("user_id", user.ID))
		return usecase.Ok[*Nothing](nil)
	}

	token, err := auth.GenerateSecureToken()
	if err != nil {
		return failed(err)
	}
	now := s.now()
	if err := s.Tokens.ReplacePasswordReset(ctx, user.ID, auth.HashToken(token), now.Add(resetTokenTTL), now); err != nil {
		return failed(err)
	}
	s.Later(ctx, func(ctx context.Context) {
		result := s.Mail.SendPasswordReset(ctx, user.Email, token, nameOrEmpty(user.Name))
		if result.OK {
			logging.FromContext(ctx, logger).Info("Password reset email sent", zap.Any("user_id", user.ID))
			return
		}
		logging.FromContext(ctx, logger).Error("Password reset email failed", zap.Any("user_id", user.ID), zap.String("reason", string(result.Reason)))
	})
	return usecase.Ok[*Nothing](nil)
}

// ResetPasswordInput is what the reset form sends.
type ResetPasswordInput struct {
	Token          string
	Password       string
	TurnstileToken string
}

// ResetPassword sets a new password for the account behind a valid, unused
// reset token.
func (s *Service) ResetPassword(ctx context.Context, in ResetPasswordInput) usecase.Result[*Nothing] {
	logger := s.Logger(moduleResetFlow)
	if in.Token == "" || in.Password == "" {
		return usecase.Invalid[*Nothing](resetFieldsRequiredMessage)
	}
	if utf8.RuneCountInString(in.Password) < auth.MinPasswordLength {
		return usecase.Invalid[*Nothing](auth.PasswordTooShortMessage)
	}
	if !s.Turnstile.Verify(ctx, in.TurnstileToken) {
		return usecase.Invalid[*Nothing](turnstileFailedMessage)
	}
	failed := func(err error) usecase.Result[*Nothing] {
		logging.FromContext(ctx, logger).Error("Error resetting password", zap.Error(err))
		s.Metrics.RecordPasswordReset(ctx, telemetry.AuthFailure)
		return usecase.Failed[*Nothing](resetFailedMessage)
	}

	reset, err := s.Tokens.FindPasswordReset(ctx, auth.HashToken(in.Token))
	if err != nil {
		return failed(err)
	}
	switch {
	case reset == nil:
		return usecase.Invalid[*Nothing](resetInvalidTokenMessage)
	case reset.ExpiresAt.Before(s.Now()):
		return usecase.Invalid[*Nothing](resetTokenExpiredMessage)
	case reset.Used:
		return usecase.Invalid[*Nothing](resetTokenUsedMessage)
	case reset.AuthMethod != nil && *reset.AuthMethod == auth.MethodGoogle:
		logging.FromContext(ctx, logger).Warn("Password reset attempted for OAuth user", zap.Any("user_id", reset.UserID))
		return usecase.Invalid[*Nothing](googleResetMessage)
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return failed(err)
	}
	consumed, err := s.Tokens.ResetPassword(ctx, reset.UserID, hash, reset.ID, s.now())
	if err != nil {
		return failed(err)
	}
	if !consumed {
		logging.FromContext(ctx, logger).Warn("Password reset token was consumed or expired by a concurrent request", zap.Any("user_id", reset.UserID))
		return usecase.Invalid[*Nothing](resetInvalidTokenMessage)
	}
	logging.FromContext(ctx, logger).Info("Password reset successfully", zap.Any("user_id", reset.UserID))
	s.Metrics.RecordPasswordReset(ctx, telemetry.AuthSuccess)
	return usecase.Ok[*Nothing](nil)
}
