package app

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
)

// minSecretBytes is the shortest AUTH_SECRET a production server accepts.
const minSecretBytes = 32

// localPublicURL is the public address of a server without AUTH_URL.
const localPublicURL = "http://localhost:"

var (
	errWeakSecret  = errors.New("AUTH_SECRET must be set to at least 32 bytes in production (openssl rand -base64 32)")
	errNoPublicURL = errors.New("AUTH_URL must be set in production")
)

// checkSessionSettings refuses a production server without a real secret
// and a public URL. Serve calls it before anything else is started.
func checkSessionSettings(cfg config.Config) error {
	if !cfg.IsProduction() {
		return nil
	}
	if len(cfg.AuthSecret) < minSecretBytes {
		return errWeakSecret
	}
	if cfg.AuthURL == "" {
		return errNoPublicURL
	}
	return nil
}

// newSessions creates the session manager from AUTH_SECRET and AUTH_URL.
// Outside production the server stays usable without either: it runs on
// localhost with a secret made up for this process, so sessions end when it
// restarts.
func newSessions(cfg config.Config, logger *zap.Logger) (*session.Manager, error) {
	if err := checkSessionSettings(cfg); err != nil {
		return nil, err
	}
	secret, publicURL := cfg.AuthSecret, cfg.AuthURL
	if secret == "" {
		random := make([]byte, minSecretBytes)
		if _, err := rand.Read(random); err != nil {
			return nil, err
		}
		secret = base64.RawURLEncoding.EncodeToString(random)
		logger.Warn("AUTH_SECRET is not set: using a temporary secret, sessions end when the server restarts")
	}
	if publicURL == "" {
		publicURL = localPublicURL + cfg.Port
	}
	return session.New(session.Config{Secret: secret, PublicURL: publicURL})
}

// sessionAuthenticator adapts the session manager to the router.
type sessionAuthenticator struct {
	sessions *session.Manager
}

// Authenticate implements httpx.Authenticator.
func (a sessionAuthenticator) Authenticate(r *http.Request) (httpx.Identity, bool) {
	current, ok := a.sessions.Read(r)
	if !ok {
		return httpx.Identity{}, false
	}
	return httpx.Identity{UserID: current.UserID, MustChangePassword: current.MustChangePassword}, true
}
