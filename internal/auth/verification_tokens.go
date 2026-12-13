package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"
)

const (
	secureTokenBytes = 32
	// DefaultVerificationHours is the lifetime of a verification code.
	DefaultVerificationHours = 24
)

// HashToken is the SHA-256 hex digest used to store a token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// GenerateSecureToken is a URL-safe random token.
func GenerateSecureToken() (string, error) {
	b := make([]byte, secureTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// GetVerificationExpiration adds hours the way Date.setHours does: on the
// wall clock of the process time zone, so a daylight saving change shifts the
// result by the difference.
func GetVerificationExpiration(now time.Time, hours int) time.Time {
	t := now.In(time.Local)
	y, m, d := t.Date()
	return time.Date(y, m, d, t.Hour()+hours, t.Minute(), t.Second(), t.Nanosecond(), time.Local)
}

// IsVerificationExpired reports a code past its expiration.
func IsVerificationExpired(expiresAt, now time.Time) bool {
	return now.After(expiresAt)
}
