package auth

import (
	"crypto/rand"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

const (
	// recoveryCodeCount is how many recovery codes are generated per set.
	recoveryCodeCount = 10
	// recoveryCodeBytes is the entropy of one recovery code.
	recoveryCodeBytes = 10
)

// GenerateRecoveryCodes creates a set of single-use recovery codes formatted
// for human entry (XXXX-XXXX-XXXX).
func GenerateRecoveryCodes() ([]string, error) {
	codes := make([]string, recoveryCodeCount)
	for i := range codes {
		b := make([]byte, recoveryCodeBytes)
		if _, err := io.ReadFull(rand.Reader, b); err != nil {
			return nil, fmt.Errorf("generate recovery code: %w", err)
		}
		codes[i] = formatRecoveryCode(b)
	}
	return codes, nil
}

// NormalizeRecoveryCode strips formatting from a recovery code for comparison.
func NormalizeRecoveryCode(code string) string {
	return strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(code), "-", ""))
}

// HashRecoveryCode returns the bcrypt hash of a normalized recovery code.
func HashRecoveryCode(normalizedCode string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(normalizedCode), BcryptCost)
	return string(hash), err
}

// CompareRecoveryCode reports whether a normalized code matches a bcrypt hash.
func CompareRecoveryCode(hash, normalizedCode string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(normalizedCode)) == nil
}

func formatRecoveryCode(b []byte) string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no I, O, 0, 1
	raw := make([]byte, 12)
	for i := range raw {
		raw[i] = alphabet[int(b[i%len(b)])%len(alphabet)]
	}
	return string(raw[0:4]) + "-" + string(raw[4:8]) + "-" + string(raw[8:12])
}
