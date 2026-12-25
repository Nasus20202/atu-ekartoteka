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
	_                  struct{}     `description:"The signed-in account as stored: id, name, e-mail, role, status and password flags."`
	ID                 string       `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Email              string       `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	Name               *string      `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Role               users.Role   `json:"role" example:"TENANT" enum:"ADMIN,TENANT" required:"true" description:"Role of the signed-in account: ADMIN or TENANT."`
	Status             users.Status `json:"status" example:"APPROVED" enum:"PENDING,APPROVED,REJECTED" required:"true" description:"Approval status of the signed-in account: PENDING, APPROVED or REJECTED."`
	EmailVerified      bool         `json:"emailVerified" description:"True when the account's e-mail address has been confirmed through the verification link." example:"true" required:"true"`
	MustChangePassword bool         `json:"mustChangePassword" description:"True when the account must set a new password at next sign-in (initial or forced change); authorization always re-reads this from the database." example:"true" required:"true"`
	// AuthMethod is how the account signs in; an account from before the
	// field existed signs in with credentials.
	AuthMethod users.AuthMethod `json:"authMethod" enum:"CREDENTIALS,GOOGLE" description:"How the account signs in: CREDENTIALS (e-mail and password) or GOOGLE." example:"CREDENTIALS" required:"true"`
	TotpStatus users.TotpStatus `json:"totpStatus" enum:"DISABLED,PENDING,ENABLED" description:"The 2FA enrollment state: DISABLED, PENDING (setup started, not confirmed) or ENABLED." example:"DISABLED" required:"true"`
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
		AuthMethod: authMethodOf(user), TotpStatus: user.TotpStatus,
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
