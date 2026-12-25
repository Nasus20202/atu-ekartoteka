package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base32"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

const (
	// totpSecretBytes is the length of a generated TOTP secret.
	totpSecretBytes = 20
	// totpPeriodSeconds is the RFC 6238 time step.
	totpPeriodSeconds = 30
	// totpDigits is the number of digits in a TOTP code.
	totpDigits = 6
	// totpSkewSteps is the clock-drift tolerance in time steps (±1 = ±30s).
	totpSkewSteps = 1
	// aesKeyBytes is the required length of the AES-256 key.
	aesKeyBytes = 32
)

// Totp status values matching the TotpStatus database enum.
const (
	TotpStatusDisabled = "DISABLED"
	TotpStatusPending  = "PENDING"
	TotpStatusEnabled  = "ENABLED"
)

var (
	// ErrInvalidEncryptionKey is returned when TOTP_ENCRYPTION_KEY is not a
	// valid base64-encoded 32-byte value.
	ErrInvalidEncryptionKey = errors.New("TOTP_ENCRYPTION_KEY must be a base64-encoded 32-byte value")
	// ErrDecryptionFailed is returned when a stored secret cannot be decrypted.
	ErrDecryptionFailed = errors.New("failed to decrypt TOTP secret")
)

// GenerateTotpSecret creates a new random TOTP secret (base32-encoded).
func GenerateTotpSecret() (string, error) {
	secret := make([]byte, totpSecretBytes)
	if _, err := io.ReadFull(rand.Reader, secret); err != nil {
		return "", fmt.Errorf("generate TOTP secret: %w", err)
	}
	return base32Encode(secret), nil
}

// TotpProvisioningURI builds the otpauth:// URI for QR code rendering.
func TotpProvisioningURI(secret, accountName, issuer string) (string, error) {
	secretBytes, err := base32Decode(secret)
	if err != nil {
		return "", fmt.Errorf("decode TOTP secret: %w", err)
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: accountName,
		Secret:      secretBytes,
		Period:      totpPeriodSeconds,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return "", fmt.Errorf("generate TOTP key: %w", err)
	}
	return key.URL(), nil
}

// ValidateTotpCode checks a 6-digit code against the secret, accepting ±1
// time step of clock drift.
func ValidateTotpCode(secret, code string, now time.Time) bool {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return false
	}
	valid, err := totp.ValidateCustom(code, secret, now, totp.ValidateOpts{
		Period:    totpPeriodSeconds,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA1,
		Skew:      totpSkewSteps,
	})
	return err == nil && valid
}

// EncryptTotpSecret encrypts a plaintext secret with AES-256-GCM using the
// provided base64-encoded 32-byte key.
func EncryptTotpSecret(plaintext, base64Key string) (string, error) {
	key, err := decodeAESKey(base64Key)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate nonce: %w", err)
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptTotpSecret decrypts a secret previously encrypted with
// EncryptTotpSecret.
func DecryptTotpSecret(ciphertext, base64Key string) (string, error) {
	key, err := decodeAESKey(base64Key)
	if err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", ErrDecryptionFailed
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("create GCM: %w", err)
	}
	if len(data) < gcm.NonceSize() {
		return "", ErrDecryptionFailed
	}
	nonce, sealed := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, sealed, nil)
	if err != nil {
		return "", ErrDecryptionFailed
	}
	return string(plaintext), nil
}

func decodeAESKey(base64Key string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(base64Key))
	if err != nil || len(key) != aesKeyBytes {
		return nil, ErrInvalidEncryptionKey
	}
	return key, nil
}

// base32Codec is the RFC 4648 base32 codec without padding, matching the
// format authenticator apps use for TOTP secrets.
var base32Codec = base32.StdEncoding.WithPadding(base32.NoPadding)

func base32Encode(b []byte) string {
	return base32Codec.EncodeToString(b)
}

func base32Decode(s string) ([]byte, error) {
	decoded, err := base32Codec.DecodeString(strings.ToUpper(strings.TrimSpace(s)))
	if err != nil {
		return nil, fmt.Errorf("invalid base32 secret: %w", err)
	}
	return decoded, nil
}
