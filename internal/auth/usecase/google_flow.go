package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

const flowSecretBytes = 32

// GoogleClient talks to Google (auth/gateway.Google).
type GoogleClient interface {
	AuthCodeURL(ctx context.Context, state, codeChallenge, nonce string) (string, error)
	Exchange(ctx context.Context, code, codeVerifier, nonce string) (auth.GoogleIdentity, error)
}

// GoogleFlow is what one Google sign-in must remember between the redirect
// to Google and the callback. The caller keeps it in a sealed cookie.
type GoogleFlow struct {
	State        string `json:"state"`
	Verifier     string `json:"verifier"`
	Nonce        string `json:"nonce"`
	CallbackPath string `json:"callbackPath"`
}

// GoogleEnabled reports whether Google sign-in is configured.
func (s *Service) GoogleEnabled() bool {
	return s.Google != nil
}

// StartGoogleSignIn creates the flow secrets and the address at Google.
func (s *Service) StartGoogleSignIn(ctx context.Context, callbackPath string) (GoogleFlow, string, error) {
	flow := GoogleFlow{CallbackPath: callbackPath}
	for _, secret := range []*string{&flow.State, &flow.Verifier, &flow.Nonce} {
		buffer := make([]byte, flowSecretBytes)
		if _, err := rand.Read(buffer); err != nil {
			return GoogleFlow{}, "", err
		}
		*secret = base64.RawURLEncoding.EncodeToString(buffer)
	}
	challenge := sha256.Sum256([]byte(flow.Verifier))
	address, err := s.Google.AuthCodeURL(ctx, flow.State, base64.RawURLEncoding.EncodeToString(challenge[:]), flow.Nonce)
	if err != nil {
		logging.FromContext(ctx, s.Logger(moduleCallbacks)).Error("Google sign-in could not start", zap.Error(err))
		return GoogleFlow{}, "", err
	}
	return flow, address, nil
}

// FinishGoogleSignIn checks the state Google sent back, exchanges the code
// and signs in the account. Every failure is logged and refused.
func (s *Service) FinishGoogleSignIn(ctx context.Context, flow GoogleFlow, state, code string) (Identity, bool) {
	logger := s.Logger(moduleCallbacks)
	if flow.State == "" || code == "" || subtle.ConstantTimeCompare([]byte(flow.State), []byte(state)) != 1 {
		logging.FromContext(ctx, logger).Warn("Google sign-in refused: the callback does not match the sign-in that started it")
		return Identity{}, false
	}
	google, err := s.Google.Exchange(ctx, code, flow.Verifier, flow.Nonce)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Google sign-in failed", zap.Error(err))
		return Identity{}, false
	}
	return s.SignInWithGoogle(ctx, google)
}
