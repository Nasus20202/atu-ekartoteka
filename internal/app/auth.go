package app

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/gateway"
	authstore "github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/config"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/session"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/webshell"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const googleCallbackPath = "/api/auth/callback/google"

// newAuthService builds the account flows on the stores and gateways.
func newAuthService(cfg config.Config, db *database.DB, shared Shared, sessions *session.Manager) *usecase.Service {
	service := &usecase.Service{
		Users:  userstore.NewUsers(db),
		Tokens: authstore.NewTokens(db),
		Mail:   email.NewService(email.ConfigFromEnv(), logging.New("email.service"), email.WithRecorder(shared.Metrics.EmailRecorder())),
		Turnstile: gateway.NewTurnstile(gateway.Config{
			SiteKey: cfg.Turnstile.SiteKey, SecretKey: cfg.Turnstile.SecretKey, VerifyURL: cfg.Turnstile.VerifyURL,
			Client: telemetry.OutgoingClient(gateway.DefaultTimeout),
		}, logging.New("turnstile")),
		Metrics:           shared.Metrics.Auth,
		Logger:            logging.New,
		Now:               time.Now,
		TotpEncryptionKey: cfg.TotpEncryptionKey,
		Later: func(ctx context.Context, task func(context.Context)) {
			go task(context.WithoutCancel(ctx))
		},
	}
	if cfg.GoogleEnabled() {
		service.Google = gateway.NewGoogle(gateway.GoogleConfig{
			ClientID: cfg.Google.ClientID, ClientSecret: cfg.Google.ClientSecret, IssuerURL: cfg.Google.IssuerURL,
			RedirectURL: sessions.Origin() + googleCallbackPath,
			Client:      telemetry.OutgoingClient(gateway.DefaultTimeout),
		}, logging.New("auth.google"))
	}
	return service
}

// pageAccess gives the page guards the account and the default apartment.
type pageAccess struct {
	users *userstore.Users
}

// FindAccount implements webshell.PageAccess.
func (p pageAccess) FindAccount(ctx context.Context, userID string) (webshell.Account, bool, error) {
	fields, err := usecase.SessionFieldsOf(ctx, p.users, userID)
	if err != nil || fields == nil {
		return webshell.Account{}, false, err
	}
	return webshell.Account{Role: string(fields.Role), Status: string(fields.Status), MustChangePassword: fields.MustChangePassword}, true, nil
}

// DefaultApartmentID implements webshell.PageAccess.
func (p pageAccess) DefaultApartmentID(ctx context.Context, userID string) (string, bool, error) {
	return p.users.DefaultApartmentID(ctx, userID)
}
