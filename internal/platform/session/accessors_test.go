package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSecureOriginAndSigningKeyAccessors(t *testing.T) {
	t.Parallel()
	secure, _ := New(Config{Secret: testSecret, PublicURL: secureURL})
	assert.True(t, secure.Secure(), "https origin must mark cookies Secure")
	got := string(secure.SigningKey())
	assert.Equal(t, testSecret, got, "signing key = %q", got)
	got = secure.Origin()
	assert.Equal(t, "https://ekartoteka.example.com", got, "origin = %q", got)

	plain, _ := New(Config{Secret: testSecret, PublicURL: plainURL})
	assert.False(t, plain.Secure(), "http origin must not mark cookies Secure")
	got = string(plain.SigningKey())
	assert.Equal(t, testSecret, got, "plain signing key = %q", got)
}
