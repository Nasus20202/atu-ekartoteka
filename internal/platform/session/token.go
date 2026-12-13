package session

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v4/jwa"
	"github.com/lestrrat-go/jwx/v4/jwt"
)

const (
	// MaxAge is the lifetime of a session.
	MaxAge = 30 * 24 * time.Hour
	// RefreshAfter is the age at which Refresh issues a new token, so that an
	// active user stays signed in without a cookie on every response.
	RefreshAfter = 24 * time.Hour
	// clockSkew is how far in the future a token may claim to be issued.
	clockSkew = time.Minute

	mustChangePasswordClaim = "mustChangePassword"
)

// Identity is the signed-in account as the token names it. It never carries
// a role or a status.
type Identity struct {
	UserID             string
	MustChangePassword bool
}

// Session is an identity with the lifetime of its token.
type Session struct {
	Identity
	IssuedAt time.Time
	Expires  time.Time
}

// signSession issues an HS256 JWT for the session, keyed with the secret.
func (m *Manager) signSession(s Session) (string, error) {
	token, err := jwt.NewBuilder().
		Subject(s.UserID).
		IssuedAt(s.IssuedAt).
		Expiration(s.Expires).
		Claim(mustChangePasswordClaim, s.MustChangePassword).
		Build()
	if err != nil {
		return "", err
	}
	signed, err := jwt.Sign(token, jwt.WithKey(jwa.HS256(), m.key))
	if err != nil {
		return "", err
	}
	return string(signed), nil
}

// compactShape reports whether token is three non-empty base64url segments.
func compactShape(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
		for _, r := range part {
			if (r < '0' && r != '-') || (r > '9' && r < 'A') || (r > 'Z' && r != '_' && r < 'a') || r > 'z' {
				return false
			}
		}
	}
	return true
}

// singleJSONPayload reports whether the token payload is one JSON document
// with nothing after it.
func singleJSONPayload(token string) bool {
	parts := strings.Split(token, ".")
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	var document map[string]json.RawMessage
	return json.Unmarshal(payload, &document) == nil
}

// readSession verifies a session JWT and returns its session. The signature
// and algorithm are checked by the JWT library; the claim shape and the
// lifetime bound are checked here, so a token this server would never issue
// is refused even with a valid signature.
func (m *Manager) readSession(token string) (Session, bool) {
	if len(token) == 0 || len(token) > maxTokenBytes || !compactShape(token) {
		return Session{}, false
	}
	if !singleJSONPayload(token) {
		return Session{}, false
	}
	parsed, err := jwt.ParseString(token, jwt.WithKey(jwa.HS256(), m.key), jwt.WithValidate(false))
	if err != nil {
		return Session{}, false
	}
	subject, hasSubject := parsed.Subject()
	issuedAt, hasIssuedAt := parsed.IssuedAt()
	expiresAt, hasExpiresAt := parsed.Expiration()
	flag, flagErr := jwt.Get[bool](parsed, mustChangePasswordClaim)
	hasFlag := flagErr == nil
	if !hasSubject || subject == "" || !hasFlag || !hasIssuedAt || !hasExpiresAt {
		return Session{}, false
	}
	s := Session{
		Identity: Identity{UserID: subject, MustChangePassword: flag},
		IssuedAt: issuedAt.UTC(),
		Expires:  expiresAt.UTC(),
	}
	lifetime := s.Expires.Sub(s.IssuedAt)
	if lifetime <= 0 || lifetime > MaxAge || s.IssuedAt.After(m.now().Add(clockSkew)) || !m.now().Before(s.Expires) {
		return Session{}, false
	}
	return s, true
}
