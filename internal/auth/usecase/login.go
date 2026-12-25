package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// Identity is the signed-in account: its ID, which the session token carries,
// and the forced password change as the database has it, for the answer.
type Identity struct {
	UserID             string
	MustChangePassword bool
}

// LoginInput is what the sign-in form sends.
type LoginInput struct {
	Email          string
	Password       string
	TurnstileToken string
	TotpCode       string
}

// LoginResult is the outcome of a login attempt.
type LoginResult int

const (
	// LoginRefused means the credentials or second factor were wrong.
	LoginRefused LoginResult = iota
	// LoginSuccess means the session may be created.
	LoginSuccess
	// LoginTotpRequired means the password was correct but a second factor is needed.
	LoginTotpRequired
)

// Login checks credentials. It returns false for every refusal; the reason
// is logged and counted, never shown, so the answer does not reveal whether
// an account exists. An error is a failure to check, not a refusal.
func (s *Service) Login(ctx context.Context, in LoginInput) (Identity, LoginResult, error) {
	logger := s.Logger(moduleProviders)
	email := auth.NormalizeEmail(in.Email)
	if email == "" || in.Password == "" {
		return Identity{}, LoginRefused, nil
	}
	refuse := func(reason telemetry.LoginFailureReason) (Identity, LoginResult, error) {
		s.Metrics.RecordLogin(ctx, telemetry.ProviderCredentials, telemetry.AuthFailure, reason)
		return Identity{}, LoginRefused, nil
	}

	// Turnstile is skipped when a TOTP code is submitted: that is the second
	// step of a login whose first step already passed Turnstile and the
	// password check (that is the only way a totp-required answer is sent).
	if s.Turnstile.Enabled() && in.TotpCode == "" {
		if in.TurnstileToken == "" {
			logging.FromContext(ctx, logger).Warn("Login attempt failed: missing Turnstile token")
			return refuse(telemetry.ReasonMissingTurnstile)
		}
		if !s.Turnstile.Verify(ctx, in.TurnstileToken) {
			logging.FromContext(ctx, logger).Warn("Login attempt failed: invalid Turnstile token")
			return refuse(telemetry.ReasonInvalidTurnstile)
		}
	}

	user, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return Identity{}, LoginRefused, err
	}
	if user == nil {
		auth.BurnPasswordComparison(logger, in.Password)
		logging.FromContext(ctx, logger).Warn("Failed login attempt: user not found")
		return refuse(telemetry.ReasonUserNotFound)
	}
	if user.Password == nil {
		auth.BurnPasswordComparison(logger, in.Password)
		logging.FromContext(ctx, logger).Error("User has no password but trying to use credentials", zap.Any("user_id", user.ID))
		return refuse(telemetry.ReasonNoPassword)
	}
	if !auth.ComparePassword(*user.Password, in.Password) {
		logging.FromContext(ctx, logger).Warn("Failed login attempt: incorrect password", zap.Any("user_id", user.ID))
		return refuse(telemetry.ReasonInvalidCredentials)
	}

	// Password is correct. Check the second factor when 2FA is enabled.
	if user.TotpStatus == users.TotpEnabled {
		result, err := s.verifySecondFactor(ctx, user, in.TotpCode)
		if err != nil {
			return Identity{}, LoginRefused, err
		}
		if result == LoginRefused {
			logging.FromContext(ctx, logger).Warn("Failed login attempt: invalid second factor", zap.Any("user_id", user.ID))
			return refuse(telemetry.ReasonInvalidCredentials)
		}
		if result == LoginTotpRequired {
			return Identity{}, LoginTotpRequired, nil
		}
	}

	logging.FromContext(ctx, logger).Info("User logged in successfully", zap.Any("user_id", user.ID), zap.String("role", string(user.Role)), zap.String("status", string(user.Status)), zap.Any("emailVerified", user.EmailVerified), zap.Any("mustChangePassword", user.MustChangePassword))
	s.Metrics.RecordLogin(ctx, telemetry.ProviderCredentials, telemetry.AuthSuccess, "")
	return Identity{UserID: user.ID, MustChangePassword: user.MustChangePassword}, LoginSuccess, nil
}

// verifySecondFactor checks the TOTP code or a recovery code for an account
// with 2FA enabled.
func (s *Service) verifySecondFactor(ctx context.Context, user *users.User, code string) (LoginResult, error) {
	if code == "" {
		return LoginTotpRequired, nil
	}
	if user.TotpSecret == nil {
		return LoginRefused, nil
	}
	secret, err := auth.DecryptTotpSecret(*user.TotpSecret, s.TotpEncryptionKey)
	if err != nil {
		return LoginRefused, err
	}
	if auth.ValidateTotpCode(secret, code, s.now()) {
		return LoginSuccess, nil
	}
	// Not a valid TOTP code — try recovery codes.
	return s.tryRecoveryCode(ctx, user.ID, code)
}

// tryRecoveryCode checks the submitted code against the unused recovery codes.
func (s *Service) tryRecoveryCode(ctx context.Context, userID, code string) (LoginResult, error) {
	normalized := auth.NormalizeRecoveryCode(code)
	codes, err := s.Users.FindUnusedRecoveryCodes(ctx, userID)
	if err != nil {
		return LoginRefused, err
	}
	for _, rc := range codes {
		if auth.CompareRecoveryCode(rc.CodeHash, normalized) {
			used, err := s.Users.MarkRecoveryCodeUsed(ctx, rc.ID, s.now())
			if err != nil {
				return LoginRefused, err
			}
			if used {
				return LoginSuccess, nil
			}
		}
	}
	return LoginRefused, nil
}

// RefreshSession reads the forced password change of a session's account. It
// returns false when the account no longer exists, and the session must end.
func (s *Service) RefreshSession(ctx context.Context, userID string) (Identity, bool, error) {
	fields, err := SessionFieldsOf(ctx, s.Users, userID)
	if err != nil {
		return Identity{}, false, err
	}
	if fields == nil {
		logging.FromContext(ctx, s.Logger(moduleCallbacks)).Warn("Session refresh failed: user no longer exists, signing out", zap.Any("user_id", userID))
		return Identity{}, false, nil
	}
	return Identity{UserID: userID, MustChangePassword: fields.MustChangePassword}, true, nil
}

// HasAdminAccess reads the approved-admin rule from the database: a demoted
// admin loses access at once.
func (s *Service) HasAdminAccess(ctx context.Context, userID string) (bool, error) {
	fields, err := SessionFieldsOf(ctx, s.Users, userID)
	if err != nil {
		return false, err
	}
	if fields == nil {
		logging.FromContext(ctx, s.Logger(moduleAdminAccess)).Warn("Admin access check failed: user no longer exists", zap.Any("user_id", userID))
		return false, nil
	}
	return auth.IsApprovedAdmin(&auth.Access{Role: fields.Role, Status: fields.Status}), nil
}
