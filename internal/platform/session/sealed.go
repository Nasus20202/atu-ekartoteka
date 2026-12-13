package session

import (
	"bytes"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"reflect"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwe"
)

// ErrInvalidToken is returned for every token that is not ours or no longer
// valid. It deliberately says nothing about the reason.
var ErrInvalidToken = errors.New("session: invalid token")

// maxTokenBytes bounds what is decoded; our tokens are far smaller.
const maxTokenBytes = 4096

var (
	errSealArguments = errors.New("session: Seal needs a purpose and a positive lifetime")
	errOpenTarget    = errors.New("session: Open needs a non-nil pointer")
)

// sealedKeyInfo namespaces the per-purpose keys derived from AUTH_SECRET.
const sealedKeyInfo = "ekartoteka sealed v1"

// purposeKey derives the 32-byte JWE key of one purpose. The purpose is part
// of the HKDF info, so a value sealed for one purpose opens for no other.
func purposeKey(secret, purpose string) ([]byte, error) {
	return hkdf.Key(sha256.New, []byte(secret), nil, sealedKeyInfo+"\x00"+purpose, 32)
}

// envelope is the claims document inside a sealed value.
type envelope struct {
	Expires *int64          `json:"exp"`
	Purpose string          `json:"purpose"`
	Value   json.RawMessage `json:"v"`
}

// decodeStrict decodes one JSON object without unknown fields or trailing data.
func decodeStrict(data []byte, target any) bool {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return false
	}
	return !decoder.More()
}

// Seal encrypts a short-lived value as a JWE (lestrrat-go/jwx), for example
// the state of a Google sign-in kept in a cookie between the two requests of
// the flow. Each purpose has its own key: a value sealed for one purpose
// opens for no other.
func (m *Manager) Seal(purpose string, v any, ttl time.Duration) (string, error) {
	if purpose == "" || ttl <= 0 {
		return "", errSealArguments
	}
	value, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	expires := m.now().Add(ttl).Unix()
	plaintext, err := json.Marshal(envelope{Expires: &expires, Purpose: purpose, Value: value})
	if err != nil {
		return "", err
	}
	key, err := purposeKey(m.secret, purpose)
	if err != nil {
		return "", err
	}
	encrypted, err := jwe.Encrypt(plaintext,
		jwe.WithKey(jwa.DIRECT(), key),
		jwe.WithContentEncryption(jwa.A256GCM()),
	)
	if err != nil {
		return "", err
	}
	return string(encrypted), nil
}

// Open decrypts a value of Seal into v, a pointer. It returns ErrInvalidToken
// for a token of another purpose or secret, a tampered or an expired one, and
// for a value that does not fit v exactly; v is then left untouched.
func (m *Manager) Open(purpose, token string, v any) error {
	if purpose == "" || len(token) > maxTokenBytes {
		return ErrInvalidToken
	}
	key, err := purposeKey(m.secret, purpose)
	if err != nil {
		return err
	}
	plaintext, err := jwe.Decrypt([]byte(token), jwe.WithKey(jwa.DIRECT(), key))
	if err != nil {
		return ErrInvalidToken
	}
	var e envelope
	if !decodeStrict(plaintext, &e) || e.Expires == nil || e.Value == nil ||
		e.Purpose != purpose || m.now().Unix() >= *e.Expires {
		return ErrInvalidToken
	}
	// Decode into a copy, so that a refused value leaves v untouched.
	target := reflect.ValueOf(v)
	if target.Kind() != reflect.Pointer || target.IsNil() {
		return errOpenTarget
	}
	decoded := reflect.New(target.Type().Elem())
	if !decodeStrict(e.Value, decoded.Interface()) {
		return ErrInvalidToken
	}
	target.Elem().Set(decoded.Elem())
	return nil
}
