package usecase

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const googleNoNameLabel = "Nie podano imienia"

var errGoogleEmailTaken = errors.New("email taken while creating the Google account")

// SignInWithGoogle signs in the account with this email, creating a pending
// tenant on the first sign-in. Only an email Google explicitly reports as
// unverified is refused.
func (s *Service) SignInWithGoogle(ctx context.Context, google auth.GoogleIdentity) (Identity, bool) {
	logger := s.Logger(moduleCallbacks)
	if google.EmailVerified != nil && !*google.EmailVerified {
		logging.FromContext(ctx, logger).Warn("Google sign-in refused: unverified email")
		s.Metrics.RecordLogin(ctx, telemetry.ProviderGoogle, telemetry.AuthFailure, telemetry.ReasonGoogleEmailUnverified)
		return Identity{}, false
	}
	identity, err := s.googleAccount(ctx, google)
	if err != nil {
		logging.FromContext(ctx, logger).Error("Error during Google sign in", zap.Error(err))
		s.Metrics.RecordLogin(ctx, telemetry.ProviderGoogle, telemetry.AuthFailure, telemetry.ReasonGoogleError)
		return Identity{}, false
	}
	s.Metrics.RecordLogin(ctx, telemetry.ProviderGoogle, telemetry.AuthSuccess, "")
	return identity, true
}

func (s *Service) googleAccount(ctx context.Context, google auth.GoogleIdentity) (Identity, error) {
	email := auth.NormalizeEmail(google.Email)
	existing, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return Identity{}, err
	}
	if existing != nil {
		return Identity{UserID: existing.ID, MustChangePassword: existing.MustChangePassword}, nil
	}

	created, err := s.Users.Create(ctx, userstore.NewAccount{
		Email: email, Name: google.Name, Role: users.RoleTenant, Status: users.StatusPending,
		EmailVerified: true, AuthMethod: users.AuthGoogle, Now: s.now(),
	})
	if err != nil {
		return Identity{}, err
	}
	if created == nil {
		return Identity{}, errGoogleEmailTaken
	}
	name := googleNoNameLabel
	if created.Name != nil && *created.Name != "" {
		name = *created.Name
	}
	s.notifyAdminsOfNewUser(ctx, created.Email, name, created.CreatedAt)
	s.Metrics.RecordRegistration(ctx, telemetry.ProviderGoogle, telemetry.AuthSuccess)
	return Identity{UserID: created.ID, MustChangePassword: created.MustChangePassword}, nil
}
