package usecase

import (
	"context"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/dates"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

const verificationExpiryHours = 24

// sendRegistrationVerification stores a hashed code and emails the plain one.
// Failures are only logged: the user can ask for a new email later.
func (s *Service) sendRegistrationVerification(ctx context.Context, user *users.User) {
	logger := s.Logger(moduleRegister)
	token, err := auth.GenerateSecureToken()
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to send verification email", zap.Error(err), zap.Any("user_id", user.ID))
		return
	}
	now := s.now()
	verification, err := s.Tokens.CreateVerification(ctx, user.ID, auth.HashToken(token),
		auth.GetVerificationExpiration(now, verificationExpiryHours), now)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to send verification email", zap.Error(err), zap.Any("user_id", user.ID))
		return
	}
	result := s.Mail.SendVerification(ctx, user.Email, token, nameOrEmpty(user.Name))
	if result.OK {
		logging.FromContext(ctx, logger).Info("Verification email sent", zap.Any("user_id", user.ID))
		return
	}
	logging.FromContext(ctx, logger).Error("Failed to send verification email", zap.Any("user_id", user.ID), zap.String("reason", string(result.Reason)))
	s.discardUnsentVerification(ctx, verification.ID, user.ID)
}

// discardUnsentVerification removes a code that never reached the user, so
// the resend limit does not block a retry.
func (s *Service) discardUnsentVerification(ctx context.Context, verificationID, userID string) {
	if err := s.Tokens.DeleteVerification(ctx, verificationID); err != nil {
		logging.FromContext(ctx, s.Logger(moduleVerification)).Error("Failed to remove unsent verification code", zap.Error(err), zap.Any("user_id", userID))
	}
}

// notifyAdminsOfNewUser emails every admin about a new account. Failures are
// only logged: a notice must never break a registration or a sign-in.
func (s *Service) notifyAdminsOfNewUser(ctx context.Context, userEmail, userName string, registeredAt time.Time) {
	logger := s.Logger(moduleNewUserNotice)
	admins, err := s.Users.FindAdminEmails(ctx)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to notify admins of new user registration", zap.Error(err))
		return
	}
	if len(admins) == 0 {
		logging.FromContext(ctx, logger).Warn("No admin users found to notify about new registration")
		return
	}
	date := dates.FormatDateTime(registeredAt)
	var wg sync.WaitGroup
	for _, admin := range admins {
		wg.Go(func() {
			result := s.Mail.SendNewUserNotificationToAdmin(ctx, admin.Email, userEmail, userName, date)
			if result.OK {
				logging.FromContext(ctx, logger).Info("Admin notified of new user registration")
				return
			}
			logging.FromContext(ctx, logger).Error("Failed to send admin notification", zap.String("reason", string(result.Reason)))
		})
	}
	wg.Wait()
	logging.FromContext(ctx, logger).Info("New user registration notifications sent to admins", zap.Int("adminCount", len(admins)))
}
