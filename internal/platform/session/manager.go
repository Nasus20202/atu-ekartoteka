package session

import (
	"errors"
	"net/http"
	"strings"
	"time"
)

const (
	// CookieName is the session cookie of a plain HTTP deployment.
	CookieName = "ekartoteka_session"
	// SecureCookieName is the session cookie of an HTTPS deployment. The
	// "__Host-" prefix makes browsers refuse it unless it is Secure, has
	// Path=/ and no Domain, so a sibling host cannot plant it.
	SecureCookieName = "__Host-" + CookieName
)

// ErrNoSecret is returned by New when AUTH_SECRET is empty.
var ErrNoSecret = errors.New("session: the secret (AUTH_SECRET) is empty")

// Config is the deployment the sessions belong to.
type Config struct {
	// Secret is AUTH_SECRET. Changing it signs everyone out.
	Secret string
	// PublicURL is AUTH_URL, the address people open. Its origin decides
	// whether cookies are Secure.
	PublicURL string
}

// Manager reads and writes the session cookie and seals short-lived values.
// It is safe for concurrent use.
type Manager struct {
	secret string
	key    []byte
	origin string
	secure bool
	now    func() time.Time
}

// New creates the manager of a deployment.
func New(cfg Config) (*Manager, error) {
	if cfg.Secret == "" {
		return nil, ErrNoSecret
	}
	origin, err := originOf(cfg.PublicURL)
	if err != nil {
		return nil, err
	}
	return &Manager{
		secret: cfg.Secret, key: []byte(cfg.Secret), origin: origin,
		secure: strings.HasPrefix(origin, schemeHTTPS+":"), now: time.Now,
	}, nil
}

// Origin is the public origin, for example "https://ekartoteka.example.com".
func (m *Manager) Origin() string { return m.origin }

// Secure reports whether cookies are marked Secure on this deployment.
func (m *Manager) Secure() bool { return m.secure }

// SigningKey is the HMAC key for signing auxiliary cookies (the
// read-your-writes marker); it never leaves the server.
func (m *Manager) SigningKey() []byte { return m.key }

// CookieName is the name of the session cookie of this deployment.
func (m *Manager) CookieName() string {
	if m.secure {
		return SecureCookieName
	}
	return CookieName
}

// Read returns the session of a request. It reads no database and writes no
// cookie; a missing, foreign, tampered or expired cookie is no session.
func (m *Manager) Read(r *http.Request) (Session, bool) {
	cookie, err := r.Cookie(m.CookieName())
	if err != nil {
		return Session{}, false
	}
	return m.readSession(cookie.Value)
}

// SignIn starts a session for the account and sets its cookie.
func (m *Manager) SignIn(w http.ResponseWriter, id Identity) (Session, error) {
	if id.UserID == "" {
		return Session{}, errors.New("session: an identity needs an account ID")
	}
	now := m.now().Truncate(time.Second).UTC()
	s := Session{Identity: id, IssuedAt: now, Expires: now.Add(MaxAge)}
	token, err := m.signSession(s)
	if err != nil {
		return Session{}, err
	}
	http.SetCookie(w, m.cookie(token, int(MaxAge/time.Second)))
	return s, nil
}

// Refresh keeps a session current. It issues a new token, valid for another
// MaxAge, when the identity changed (after the account was re-read from the
// database) or when the token is older than RefreshAfter; otherwise it
// returns the session untouched and writes nothing.
func (m *Manager) Refresh(w http.ResponseWriter, s Session, id Identity) (Session, error) {
	if id == s.Identity && m.now().Sub(s.IssuedAt) < RefreshAfter {
		return s, nil
	}
	return m.SignIn(w, id)
}

// SignOut removes the session cookie.
func (m *Manager) SignOut(w http.ResponseWriter) {
	http.SetCookie(w, m.cookie("", -1))
}

func (m *Manager) cookie(value string, maxAge int) *http.Cookie {
	//nolint:gosec // G124: Secure follows the public origin; a plain HTTP deployment (local development, E2E) could not keep a Secure cookie. // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is m.secure from the public origin
	return &http.Cookie{ // nosemgrep: go.lang.security.audit.net.cookie-missing-secure.cookie-missing-secure -- Secure is m.secure from the public origin
		Name: m.CookieName(), Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: m.secure, SameSite: http.SameSiteLaxMode,
	}
}
