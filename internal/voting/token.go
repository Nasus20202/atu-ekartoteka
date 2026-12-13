package voting

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"regexp"
	"time"
)

const (
	tokenBytes  = 32
	msPerMinute = 60_000
)

var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// GenerateConfirmationToken returns 256 random bits, so the link cannot be guessed and needs no attempt limit.
func GenerateConfirmationToken() (string, error) {
	buffer := make([]byte, tokenBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

// IsConfirmationTokenFormat reports whether the value has the generated format.
func IsConfirmationTokenFormat(value string) bool { return tokenPattern.MatchString(value) }

// HashConfirmationToken hashes a token: only the hash is stored, so a leaked table cannot be turned into links.
func HashConfirmationToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ConfirmationExpiry is when a link issued now stops working.
func ConfirmationExpiry(now time.Time) time.Time {
	return now.Add(ConfirmationTTLMinutes * time.Minute)
}

// RateLimitWindowStart is the start of the window in which a user may have only one link.
func RateLimitWindowStart(now time.Time) time.Time {
	return now.Add(-RateLimitMinutes * time.Minute)
}

// MinutesUntilNextLink is the whole minutes left before another link may be sent; zero once the window is over.
func MinutesUntilNextLink(issuedAt, now time.Time) int {
	msLeft := issuedAt.UnixMilli() + RateLimitMinutes*msPerMinute - now.UnixMilli()
	if msLeft <= 0 {
		return 0
	}
	return int((msLeft + msPerMinute - 1) / msPerMinute)
}
