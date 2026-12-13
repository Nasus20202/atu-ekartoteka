package auth

import (
	"sync"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

// BcryptCost is the work factor of every password hash.
const BcryptCost = 10

const (
	timingDummyPassword = "timing-equalisation-placeholder"
	bcryptMaxBytes      = 72
)

// HashPassword writes a $2b$ hash that the Node bcrypt package verifies. Like
// bcrypt itself it uses only the first 72 bytes of the password.
func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword(truncate(password), BcryptCost)
	return string(hash), err
}

// ComparePassword reports whether password matches hash; a malformed hash
// does not match.
func ComparePassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), truncate(password)) == nil
}

func truncate(password string) []byte {
	b := []byte(password)
	if len(b) > bcryptMaxBytes {
		b = b[:bcryptMaxBytes]
	}
	return b
}

var (
	dummyOnce    sync.Once
	dummyHash    string
	errDummyHash error
)

// BurnPasswordComparison spends the same bcrypt work as a real comparison so
// the response time does not reveal whether the account exists.
func BurnPasswordComparison(logger *zap.Logger, password string) {
	dummyOnce.Do(func() { dummyHash, errDummyHash = HashPassword(timingDummyPassword) })
	if errDummyHash != nil {
		if logger == nil {
			logger = zap.NewNop()
		}
		logger.Warn("Dummy password comparison failed", zap.Error(errDummyHash))
		return
	}
	ComparePassword(dummyHash, password)
}
