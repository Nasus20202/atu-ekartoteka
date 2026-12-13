package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// Me is the caller as the database sees them (`GET /api/account/me`).
type Me struct {
	ID                 string       `json:"id"`
	Email              string       `json:"email"`
	Name               *string      `json:"name"`
	Role               users.Role   `json:"role"`
	Status             users.Status `json:"status"`
	EmailVerified      bool         `json:"emailVerified"`
	MustChangePassword bool         `json:"mustChangePassword"`
	// AuthMethod is how the account signs in; an account from before the
	// field existed signs in with credentials.
	AuthMethod users.AuthMethod `json:"authMethod"`
}

// FindMe returns the account of the session, or nil when it no longer exists.
func (s *Service) FindMe(ctx context.Context, userID string) (*Me, error) {
	user, err := s.Users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return nil, err
	}
	return &Me{
		ID: user.ID, Email: user.Email, Name: user.Name, Role: user.Role, Status: user.Status,
		EmailVerified: user.EmailVerified, MustChangePassword: user.MustChangePassword,
		AuthMethod: authMethodOf(user),
	}, nil
}

// CleanupExpiredVerifications removes expired and used verification codes.
func (s *Service) CleanupExpiredVerifications(ctx context.Context) error {
	logger := s.Logger(moduleCleanupCodes)
	count, err := s.Tokens.DeleteExpiredVerifications(ctx, s.now())
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to clean up verification codes", zap.Error(err))
		return err
	}
	logging.FromContext(ctx, logger).Info("Cleaned up expired verification codes", zap.Any("deletedCount", count))
	return nil
}

// CleanupExpiredPasswordResets removes expired and used reset tokens.
func (s *Service) CleanupExpiredPasswordResets(ctx context.Context) error {
	logger := s.Logger(moduleCleanupResets)
	now := s.now()
	count, err := s.Tokens.DeleteExpiredPasswordResets(ctx, now)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Failed to cleanup expired password reset tokens", zap.Error(err))
		return err
	}
	logging.FromContext(ctx, logger).Info("Cleaned up expired or used password reset tokens", zap.Any("deletedCount", count), zap.Any("timestamp", isotime.Format(now)))
	return nil
}

func authMethodOf(user *users.User) users.AuthMethod {
	if user.AuthMethod == nil {
		return users.AuthCredentials
	}
	return *user.AuthMethod
}
