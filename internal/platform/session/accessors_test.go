package session

import (
	"testing"
)

func TestSecureOriginAndSigningKeyAccessors(t *testing.T) {
	secure, _ := New(Config{Secret: testSecret, PublicURL: secureURL})
	if !secure.Secure() {
		t.Error("https origin must mark cookies Secure")
	}
	if got := string(secure.SigningKey()); got != testSecret {
		t.Errorf("signing key = %q", got)
	}
	if got := secure.Origin(); got != "https://ekartoteka.example.com" {
		t.Errorf("origin = %q", got)
	}

	plain, _ := New(Config{Secret: testSecret, PublicURL: plainURL})
	if plain.Secure() {
		t.Error("http origin must not mark cookies Secure")
	}
	if got := string(plain.SigningKey()); got != testSecret {
		t.Errorf("plain signing key = %q", got)
	}
}
