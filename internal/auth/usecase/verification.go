package usecase

import (
	"context"
	"fmt"
	"math"
	"time"
	"unicode/utf8"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const (
	tokenRequiredMessage   = "Verification token is required"
	invalidTokenMessage    = "Invalid verification token"       //nolint:gosec // G101: a user message, not a credential
	tokenUsedMessage       = "This token has already been used" //nolint:gosec // G101: a user message, not a credential
	tokenExpiredMessage    = "The verification token has expired. Request a new link."
	verifyFailedMessage    = "Failed to verify the email"
	userNotFoundMessage    = "User not found"
	alreadyVerifiedMessage = "Email is already verified"
	sendFailedMessage      = "Failed to send the email"
	resentMessage          = "Verification email has been sent again"

	resendWindow       = 5 * time.Minute
	fingerprintLength  = 12
	resendWaitTemplate = "Wait %d min before resending"
)

// Nothing is the data of a use case that returns none.
type Nothing struct{}

// Resent is the answer of a resent verification email.
type Resent struct {
	_       struct{} `description:"Outcome of resending the verification e-mail."`
	Message string   `json:"message" example:"Invalid amount on line 12" required:"true" description:"Result text of the resend request, in English."`
}

// VerifyEmail marks the email as verified when the token is valid and unused.
func (s *Service) VerifyEmail(ctx context.Context, token string) usecase.Result[*Nothing] {
	logger := s.Logger(moduleVerifyEmail)
	if token == "" {
		return usecase.Invalid[*Nothing](tokenRequiredMessage)
	}
	hashed := auth.HashToken(token)
	verification, err := s.Tokens.FindVerificationByCode(ctx, hashed)
	if err != nil {
		return s.verifyFailed(ctx, err)
	}
	switch {
	case verification == nil:
		logging.FromContext(ctx, logger).Warn("Invalid verification token", zap.Int("tokenLength", utf8.RuneCountInString(token)), zap.Any("tokenFingerprint", hashed[:fingerprintLength]))
		return usecase.Invalid[*Nothing](invalidTokenMessage)
	case verification.Verified:
		logging.FromContext(ctx, logger).Info("Token already used", zap.Any("user_id", verification.UserID))
		return usecase.Invalid[*Nothing](tokenUsedMessage)
	case auth.IsVerificationExpired(verification.ExpiresAt, s.Now()):
		logging.FromContext(ctx, logger).Warn("Verification token expired", zap.Any("user_id", verification.UserID), zap.Any("expiresAt", verification.ExpiresAt))
		return usecase.Invalid[*Nothing](tokenExpiredMessage)
	}

	consumed, err := s.Tokens.VerifyEmail(ctx, verification.UserID, verification.ID, s.now())
	if err != nil {
		return s.verifyFailed(ctx, err)
	}
	if !consumed {
		logging.FromContext(ctx, logger).Info("Verification token consumed by a concurrent request", zap.Any("user_id", verification.UserID))
		return usecase.Invalid[*Nothing](tokenUsedMessage)
	}
	logging.FromContext(ctx, logger).Info("Email verified successfully", zap.Any("user_id", verification.UserID))
	s.Metrics.RecordEmailVerification(ctx, telemetry.AuthSuccess)
	return usecase.Ok[*Nothing](nil)
}

func (s *Service) verifyFailed(ctx context.Context, err error) usecase.Result[*Nothing] {
	logging.FromContext(ctx, s.Logger(moduleVerifyEmail)).Error("Email verification error", zap.Error(err))
	s.Metrics.RecordEmailVerification(ctx, telemetry.AuthFailure)
	return usecase.Failed[*Nothing](verifyFailedMessage)
}

// ResendVerification replaces the user's verification code and emails it
// again, at most once per five minutes.
func (s *Service) ResendVerification(ctx context.Context, userID string) usecase.Result[Resent] {
	logger := s.Logger(moduleVerification)
	failed := func(err error) usecase.Result[Resent] {
		logging.FromContext(ctx, logger).Error("Error resending verification email", zap.Error(err))
		return usecase.Failed[Resent](sendFailedMessage)
	}
	user, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		return failed(err)
	}
	if user == nil {
		return usecase.NotFound[Resent](userNotFoundMessage)
	}
	if user.EmailVerified {
		return usecase.Invalid[Resent](alreadyVerifiedMessage)
	}
	now := s.now()
	recent, err := s.Tokens.FindRecentVerification(ctx, user.ID, now.Add(-resendWindow))
	if err != nil {
		return failed(err)
	}
	if recent != nil {
		wait := math.Ceil(recent.CreatedAt.Add(resendWindow).Sub(now).Minutes())
		return usecase.Failed[Resent](fmt.Sprintf(resendWaitTemplate, int(wait)))
	}

	// The earlier code stays valid until the new one is delivered.
	token, err := auth.GenerateSecureToken()
	if err != nil {
		return failed(err)
	}
	verification, err := s.Tokens.CreateVerification(ctx, user.ID, auth.HashToken(token),
		auth.GetVerificationExpiration(now, verificationExpiryHours), now)
	if err != nil {
		return failed(err)
	}
	if result := s.Mail.SendVerification(ctx, user.Email, token, nameOrEmpty(user.Name)); !result.OK {
		s.discardUnsentVerification(ctx, verification.ID, user.ID)
		return usecase.Failed[Resent](sendFailedMessage)
	}
	// Superseded codes expire on their own if this cleanup fails.
	if err := s.Tokens.DeleteOtherVerifications(ctx, user.ID, verification.ID); err != nil {
		logging.FromContext(ctx, logger).Error("Failed to remove superseded verification codes", zap.Error(err), zap.Any("user_id", user.ID))
	}
	logging.FromContext(ctx, logger).Info("Verification email resent", zap.Any("user_id", user.ID))
	return usecase.Ok(Resent{Message: resentMessage})
}
