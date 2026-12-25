package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testEncryptionKey = "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=" // "0123456789abcdef0123456789abcdef" base64

func TestGenerateTotpSecret(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)
	assert.NotEmpty(t, secret)
	// Base32 alphabet only
	for _, c := range secret {
		assert.Contains(t, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567", string(c))
	}
	// 20 bytes -> 32 base32 chars
	assert.Len(t, secret, 32)
}

func TestTotpSecretRoundTrip(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)
	decoded, err := base32Decode(secret)
	require.NoError(t, err)
	assert.Len(t, decoded, totpSecretBytes)
	reencoded := base32Encode(decoded)
	assert.Equal(t, secret, reencoded)
}

func TestTotpProvisioningURI(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)
	uri, err := TotpProvisioningURI(secret, "user@example.com", "ATU Ekartoteka")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(uri, "otpauth://totp/"))
	assert.Contains(t, uri, "issuer=ATU%20Ekartoteka")
	assert.Contains(t, uri, "user@example.com")
	assert.Contains(t, uri, "secret="+secret)
}

func TestValidateTotpCode(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)
	now := time.Now().UTC().Truncate(time.Second)

	// Generate a valid code for the current time
	validCode, err := totp.GenerateCode(secret, now)
	require.NoError(t, err)

	assert.True(t, ValidateTotpCode(secret, validCode, now), "valid code should pass")
	assert.False(t, ValidateTotpCode(secret, "000000", now), "wrong code should fail")
	assert.False(t, ValidateTotpCode(secret, "12345", now), "short code should fail")
	assert.False(t, ValidateTotpCode(secret, "1234567", now), "long code should fail")
	assert.False(t, ValidateTotpCode(secret, "", now), "empty code should fail")
}

func TestValidateTotpCodeDrift(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)
	now := time.Now().UTC().Truncate(time.Second)

	// Code from 30 seconds ago should still be valid (±1 step skew)
	pastCode, err := totp.GenerateCode(secret, now.Add(-30*time.Second))
	require.NoError(t, err)
	assert.True(t, ValidateTotpCode(secret, pastCode, now), "code from 1 step ago should pass with skew=1")

	// Code from 90 seconds ago should NOT be valid
	oldCode, err := totp.GenerateCode(secret, now.Add(-90*time.Second))
	require.NoError(t, err)
	assert.False(t, ValidateTotpCode(secret, oldCode, now), "code from 3 steps ago should fail")
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plaintext := "JBSWY3DPEHPK3PXP"
	encrypted, err := EncryptTotpSecret(plaintext, testEncryptionKey)
	require.NoError(t, err)
	assert.NotEqual(t, plaintext, encrypted)

	decrypted, err := DecryptTotpSecret(encrypted, testEncryptionKey)
	require.NoError(t, err)
	assert.Equal(t, plaintext, decrypted)
}

func TestEncryptWithInvalidKey(t *testing.T) {
	_, err := EncryptTotpSecret("secret", "not-valid-base64!!!")
	require.ErrorIs(t, err, ErrInvalidEncryptionKey)

	// Valid base64 but wrong length
	shortKey := base64.StdEncoding.EncodeToString([]byte("too-short"))
	_, err = EncryptTotpSecret("secret", shortKey)
	require.ErrorIs(t, err, ErrInvalidEncryptionKey)
}

func TestDecryptWithWrongKey(t *testing.T) {
	plaintext := "JBSWY3DPEHPK3PXP"
	encrypted, err := EncryptTotpSecret(plaintext, testEncryptionKey)
	require.NoError(t, err)

	// Different valid key
	otherKey := base64.StdEncoding.EncodeToString([]byte("fedcba9876543210fedcba9876543210"))
	_, err = DecryptTotpSecret(encrypted, otherKey)
	require.ErrorIs(t, err, ErrDecryptionFailed)
}

func TestDecryptInvalidCiphertext(t *testing.T) {
	_, err := DecryptTotpSecret("not-base64!!!", testEncryptionKey)
	require.ErrorIs(t, err, ErrDecryptionFailed)

	_, err = DecryptTotpSecret(base64.StdEncoding.EncodeToString([]byte("short")), testEncryptionKey)
	require.ErrorIs(t, err, ErrDecryptionFailed)
}

func TestGenerateRecoveryCodes(t *testing.T) {
	codes, err := GenerateRecoveryCodes()
	require.NoError(t, err)
	assert.Len(t, codes, recoveryCodeCount)

	for _, code := range codes {
		// Format: XXXX-XXXX-XXXX
		parts := strings.Split(code, "-")
		require.Len(t, parts, 3, "code should have 3 parts: %s", code)
		for _, part := range parts {
			assert.Len(t, part, 4, "each part should be 4 chars: %s", code)
		}
	}

	// Codes should be unique
	seen := make(map[string]bool)
	for _, code := range codes {
		assert.False(t, seen[code], "duplicate code: %s", code)
		seen[code] = true
	}
}

func TestNormalizeRecoveryCode(t *testing.T) {
	assert.Equal(t, "ABCD1234EFGH", NormalizeRecoveryCode("abcd-1234-efgh"))
	assert.Equal(t, "ABCD1234EFGH", NormalizeRecoveryCode("ABCD-1234-EFGH"))
	assert.Equal(t, "ABCD1234EFGH", NormalizeRecoveryCode("  abcd-1234-efgh  "))
	assert.Equal(t, "ABCD1234EFGH", NormalizeRecoveryCode("ABCD1234EFGH"))
}

func TestTotpProvisioningURIInvalidInput(t *testing.T) {
	secret, err := GenerateTotpSecret()
	require.NoError(t, err)

	// A secret outside the base32 alphabet fails the decode.
	_, err = TotpProvisioningURI("not-valid-base32!!!", "user@example.com", "ATU Ekartoteka")
	require.Error(t, err)

	// The underlying key generation refuses a missing account name.
	_, err = TotpProvisioningURI(secret, "", "ATU Ekartoteka")
	require.Error(t, err)
}

func TestDecryptWithInvalidKey(t *testing.T) {
	_, err := DecryptTotpSecret("anything", "not-valid-base64!!!")
	require.ErrorIs(t, err, ErrInvalidEncryptionKey)

	// Valid base64 but wrong length.
	shortKey := base64.StdEncoding.EncodeToString([]byte("too-short"))
	_, err = DecryptTotpSecret("anything", shortKey)
	require.ErrorIs(t, err, ErrInvalidEncryptionKey)
}

func TestRecoveryCodeHashAndCompare(t *testing.T) {
	hash, err := HashRecoveryCode("ABCD1234EFGH")
	require.NoError(t, err)
	assert.NotEqual(t, "ABCD1234EFGH", hash, "the plaintext must never be stored")

	assert.True(t, CompareRecoveryCode(hash, "ABCD1234EFGH"))
	assert.False(t, CompareRecoveryCode(hash, "WXYZ9876KLMN"), "a different code must not match")
	assert.False(t, CompareRecoveryCode("not-a-bcrypt-hash", "ABCD1234EFGH"), "a malformed hash must not match")
}
