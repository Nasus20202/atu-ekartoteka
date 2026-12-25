// Package usecase holds the account flows: registration, sign-in, email
// verification, password reset, profile changes and the token cleanups.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// Users is the account store.
type Users interface {
	FindByEmail(ctx context.Context, email string) (*users.User, error)
	FindByID(ctx context.Context, id string) (*users.User, error)
	FindSessionFields(ctx context.Context, id string) (*userstore.SessionFields, error)
	FindTotpFields(ctx context.Context, id string) (*userstore.TotpFields, error)
	Create(ctx context.Context, account userstore.NewAccount) (*users.User, error)
	CreateFirstAdmin(ctx context.Context, account userstore.NewAccount) (*users.User, error)
	UpdateProfile(ctx context.Context, id string, change userstore.ProfileChange) (*users.User, error)
	FindAdminEmails(ctx context.Context) ([]userstore.AdminRecipient, error)
	SetTotpPending(ctx context.Context, id, encryptedSecret string, now time.Time) (*users.User, error)
	ConfirmTotpWithCodes(ctx context.Context, id string, codeHashes []string, now time.Time) (*users.User, error)
	DisableTotpWithCleanup(ctx context.Context, id string, now time.Time) (*users.User, error)
	ReplaceRecoveryCodes(ctx context.Context, userID string, codeHashes []string, now time.Time) error
	FindUnusedRecoveryCodes(ctx context.Context, userID string) ([]userstore.StoredRecoveryCode, error)
	MarkRecoveryCodeUsed(ctx context.Context, id string, now time.Time) (bool, error)
}

// Tokens is the verification code and reset token store.
type Tokens interface {
	CreateVerification(ctx context.Context, userID, hashedCode string, expiresAt, now time.Time) (store.Verification, error)
	FindVerificationByCode(ctx context.Context, hashedCode string) (*store.Verification, error)
	FindRecentVerification(ctx context.Context, userID string, since time.Time) (*store.Verification, error)
	VerifyEmail(ctx context.Context, userID, verificationID string, now time.Time) (bool, error)
	DeleteVerification(ctx context.Context, id string) error
	DeleteOtherVerifications(ctx context.Context, userID, keepID string) error
	DeleteExpiredVerifications(ctx context.Context, now time.Time) (int64, error)
	ReplacePasswordReset(ctx context.Context, userID, hashedToken string, expiresAt, now time.Time) error
	FindPasswordReset(ctx context.Context, hashedToken string) (*store.PasswordReset, error)
	ResetPassword(ctx context.Context, userID, passwordHash, resetID string, now time.Time) (bool, error)
	DeleteExpiredPasswordResets(ctx context.Context, now time.Time) (int64, error)
}

// Mailer sends the account emails.
type Mailer interface {
	SendVerification(ctx context.Context, to, token, name string) email.Result
	SendPasswordReset(ctx context.Context, to, token, name string) email.Result
	SendNewUserNotificationToAdmin(ctx context.Context, adminEmail, userEmail, userName, registrationDate string) email.Result
}

// Turnstile verifies bot challenges; Verify passes when it is disabled.
type Turnstile interface {
	Enabled() bool
	Verify(ctx context.Context, token string) bool
}

// Metrics records the ekartoteka.auth counters.
type Metrics interface {
	RecordLogin(ctx context.Context, provider telemetry.AuthProvider, result telemetry.AuthResult, reason telemetry.LoginFailureReason)
	RecordRegistration(ctx context.Context, provider telemetry.AuthProvider, result telemetry.AuthResult)
	RecordPasswordReset(ctx context.Context, result telemetry.AuthResult)
	RecordEmailVerification(ctx context.Context, result telemetry.AuthResult)
}

// Service runs the account flows.
type Service struct {
	Users     Users
	Tokens    Tokens
	Mail      Mailer
	Turnstile Turnstile
	Metrics   Metrics
	// TotpEncryptionKey is the base64-encoded AES-256 key for TOTP secret
	// encryption at rest.
	TotpEncryptionKey string
	// Google is nil when Google sign-in is not configured.
	Google GoogleClient
	// Logger returns the logger of a module ("auth.register",
	// "auth.providers", ...).
	Logger func(module string) *zap.Logger
	// Now is the clock of token expiry; time.Now in production.
	Now func() time.Time
	// Later runs work after the response has been sent (the password reset
	// email), so the response time does not reveal whether an account exists.
	// The task gets a context that is not canceled with the request.
	Later func(ctx context.Context, task func(ctx context.Context))
}

// Log module names.
const (
	moduleRegister      = "auth.register"
	moduleVerifyEmail   = "auth.verify-email"
	moduleVerification  = "auth.verification"
	moduleForgotReset   = "auth.forgot-password"
	moduleResetFlow     = "auth.reset-password"
	moduleProfile       = "auth.profile"
	moduleProviders     = "auth.providers"
	moduleCallbacks     = "auth.callbacks"
	moduleAdminAccess   = "auth.admin-access"
	moduleNewUserNotice = "auth.notifications"
	moduleCleanupCodes  = "cron.cleanup-verifications"
	moduleCleanupResets = "cron.cleanup-password-resets"
	moduleTotp          = "auth.totp"
)

// Shared API messages (English; the SPA translates them for display).
const (
	turnstileFailedMessage = "Invalid Turnstile confirmation"
	googlePasswordMessage  = "A Google account cannot change its password. Use Google sign-in."
)

// now is the current time at the database's millisecond precision.
func (s *Service) now() time.Time {
	return s.Now().UTC().Truncate(time.Millisecond)
}

// nameOrEmpty is the name an email greets with: none when it is not set.
func nameOrEmpty(name *string) string {
	if name == nil {
		return ""
	}
	return *name
}
