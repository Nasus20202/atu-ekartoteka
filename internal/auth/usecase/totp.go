package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

const (
	totpSetupFailedMessage    = "Failed to set up two-factor authentication"
	totpConfirmFailedMessage  = "Failed to confirm two-factor authentication"
	totpDisableFailedMessage  = "Failed to disable two-factor authentication"
	totpInvalidCodeMessage    = "Invalid authentication code"
	totpNotPendingMessage     = "No pending two-factor authentication setup"
	totpAlreadyEnabledMessage = "Two-factor authentication is already enabled"
)

// TotpSetupResult is the answer of a 2FA setup request.
type TotpSetupResult struct {
	Secret          string   `json:"secret" description:"The base32-encoded TOTP secret for manual entry." example:"JBSWY3DPEHPK3PXP" required:"true"`
	ProvisioningURI string   `json:"provisioningUri" description:"The otpauth:// URI for QR code rendering." example:"otpauth://totp/ATU%20Ekartoteka:user@example.com?secret=JBSWY3DPEHPK3PXP&issuer=ATU%20Ekartoteka" required:"true"`
	RecoveryCodes   []string `json:"recoveryCodes" description:"Single-use recovery codes, shown once." example:"[\"ABCD-EFGH-IJKL\",\"MNOP-QRST-UVWX\"]" required:"true"`
}

// TotpConfirmResult is the answer of a 2FA confirmation.
type TotpConfirmResult struct {
	RecoveryCodes []string `json:"recoveryCodes" description:"Single-use recovery codes, shown once." example:"[\"ABCD-EFGH-IJKL\",\"MNOP-QRST-UVWX\"]" required:"true"`
}

// SetupTotp generates a new TOTP secret and recovery codes, stores the
// encrypted secret as pending, and returns everything the user needs to
// configure their authenticator app.
func (s *Service) SetupTotp(ctx context.Context, userID string) usecase.Result[TotpSetupResult] {
	logger := s.Logger(moduleTotp)
	user, err := s.Users.FindByID(ctx, userID)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}
	if user == nil {
		return usecase.NotFound[TotpSetupResult]("User not found")
	}
	if user.TotpStatus == users.TotpEnabled {
		return usecase.Invalid[TotpSetupResult](totpAlreadyEnabledMessage)
	}

	secret, err := auth.GenerateTotpSecret()
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}
	encrypted, err := auth.EncryptTotpSecret(secret, s.TotpEncryptionKey)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}
	if _, err := s.Users.SetTotpPending(ctx, userID, encrypted, s.now()); err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}

	uri, err := auth.TotpProvisioningURI(secret, user.Email, "ATU Ekartoteka")
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}
	recoveryCodes, err := auth.GenerateRecoveryCodes()
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpSetupFailedMessage, zap.Error(err))
		return usecase.Failed[TotpSetupResult](totpSetupFailedMessage)
	}

	logging.FromContext(ctx, logger).Info("TOTP setup initiated", zap.Any("user_id", userID))
	return usecase.Ok(TotpSetupResult{
		Secret: secret, ProvisioningURI: uri, RecoveryCodes: recoveryCodes,
	})
}

// ConfirmTotp validates a TOTP code against the pending secret and, on
// success, enables 2FA and stores the recovery code hashes in one transaction.
func (s *Service) ConfirmTotp(ctx context.Context, userID, code string, recoveryCodes []string) usecase.Result[TotpConfirmResult] {
	logger := s.Logger(moduleTotp)
	fields, err := s.Users.FindTotpFields(ctx, userID)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpConfirmFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpConfirmFailedMessage)
	}
	if fields == nil {
		return usecase.NotFound[TotpConfirmResult]("User not found")
	}
	if fields.Status != users.TotpPending || fields.Secret == nil {
		return usecase.Invalid[TotpConfirmResult](totpNotPendingMessage)
	}

	secret, err := auth.DecryptTotpSecret(*fields.Secret, s.TotpEncryptionKey)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpConfirmFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpConfirmFailedMessage)
	}
	if !auth.ValidateTotpCode(secret, code, s.now()) {
		logging.FromContext(ctx, logger).Warn("TOTP confirmation failed: invalid code", zap.Any("user_id", userID))
		return usecase.Invalid[TotpConfirmResult](totpInvalidCodeMessage)
	}

	hashes, err := hashRecoveryCodes(recoveryCodes)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpConfirmFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpConfirmFailedMessage)
	}
	if _, err := s.Users.ConfirmTotpWithCodes(ctx, userID, hashes, s.now()); err != nil {
		logging.FromContext(ctx, logger).Error(totpConfirmFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpConfirmFailedMessage)
	}

	logging.FromContext(ctx, logger).Info("TOTP enabled", zap.Any("user_id", userID))
	return usecase.Ok(TotpConfirmResult{RecoveryCodes: recoveryCodes})
}

// DisableTotp validates a current TOTP code and, on success, disables 2FA
// and removes all recovery codes in one transaction.
func (s *Service) DisableTotp(ctx context.Context, userID, code string) usecase.Result[struct{}] {
	logger := s.Logger(moduleTotp)
	if !s.validateCurrentTotpCode(ctx, userID, code) {
		return usecase.Invalid[struct{}](totpInvalidCodeMessage)
	}
	if _, err := s.Users.DisableTotpWithCleanup(ctx, userID, s.now()); err != nil {
		logging.FromContext(ctx, logger).Error(totpDisableFailedMessage, zap.Error(err))
		return usecase.Failed[struct{}](totpDisableFailedMessage)
	}
	logging.FromContext(ctx, logger).Info("TOTP disabled", zap.Any("user_id", userID))
	return usecase.Ok(struct{}{})
}

// RegenerateRecoveryCodes validates a current TOTP code and, on success,
// replaces all recovery codes with a new set in one transaction.
func (s *Service) RegenerateRecoveryCodes(ctx context.Context, userID, code string) usecase.Result[TotpConfirmResult] {
	logger := s.Logger(moduleTotp)
	if !s.validateCurrentTotpCode(ctx, userID, code) {
		return usecase.Invalid[TotpConfirmResult](totpInvalidCodeMessage)
	}
	codes, err := auth.GenerateRecoveryCodes()
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpDisableFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpDisableFailedMessage)
	}
	hashes, err := hashRecoveryCodes(codes)
	if err != nil {
		logging.FromContext(ctx, logger).Error(totpDisableFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpDisableFailedMessage)
	}
	if err := s.Users.ReplaceRecoveryCodes(ctx, userID, hashes, s.now()); err != nil {
		logging.FromContext(ctx, logger).Error(totpDisableFailedMessage, zap.Error(err))
		return usecase.Failed[TotpConfirmResult](totpDisableFailedMessage)
	}
	logging.FromContext(ctx, logger).Info("Recovery codes regenerated", zap.Any("user_id", userID))
	return usecase.Ok(TotpConfirmResult{RecoveryCodes: codes})
}

// validateCurrentTotpCode checks a code against the active TOTP secret.
func (s *Service) validateCurrentTotpCode(ctx context.Context, userID, code string) bool {
	fields, err := s.Users.FindTotpFields(ctx, userID)
	if err != nil || fields == nil || fields.Status != users.TotpEnabled || fields.Secret == nil {
		return false
	}
	secret, err := auth.DecryptTotpSecret(*fields.Secret, s.TotpEncryptionKey)
	if err != nil {
		return false
	}
	return auth.ValidateTotpCode(secret, code, s.now())
}

// hashRecoveryCodes normalizes and bcrypt-hashes a set of recovery codes.
func hashRecoveryCodes(codes []string) ([]string, error) {
	hashes := make([]string, len(codes))
	for i, code := range codes {
		hash, err := auth.HashRecoveryCode(auth.NormalizeRecoveryCode(code))
		if err != nil {
			return nil, err
		}
		hashes[i] = hash
	}
	return hashes, nil
}
