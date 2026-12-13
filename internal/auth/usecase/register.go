package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

const (
	adminExistsMessage        = "An administrator already exists in the system"
	registrationFailedMessage = "Failed to create the account"
	noNameLabel               = "Brak imienia"
)

// RegisterInput is what the registration form sends. A field the browser
// did not send as text is empty.
type RegisterInput struct {
	Email          string
	Password       string
	Name           string
	IsFirstAdmin   bool
	TurnstileToken string
}

// Registered is a created account; the caller signs it in.
type Registered struct {
	Identity             Identity
	RequiresVerification bool
}

// Register creates the first admin or a pending tenant who gets a
// verification email; the admins are told about a new tenant.
func (s *Service) Register(ctx context.Context, in RegisterInput) usecase.Result[Registered] {
	logger := s.Logger(moduleRegister)
	email := auth.NormalizeEmail(in.Email)
	logging.FromContext(ctx, logger).Info("Registration attempt", zap.Any("isFirstAdmin", in.IsFirstAdmin))

	if message := auth.ValidateCredentials(email, in.Password); message != "" {
		return usecase.Invalid[Registered](message)
	}
	if s.Turnstile.Enabled() && !s.Turnstile.Verify(ctx, in.TurnstileToken) {
		logging.FromContext(ctx, logger).Warn("Registration failed: invalid Turnstile token")
		return usecase.Invalid[Registered](turnstileFailedMessage)
	}

	user, result := s.createAccount(ctx, email, in)
	if user == nil {
		return result
	}
	if !in.IsFirstAdmin {
		s.sendRegistrationVerification(ctx, user)
		name := noNameLabel
		if user.Name != nil && *user.Name != "" {
			name = *user.Name
		}
		s.notifyAdminsOfNewUser(ctx, user.Email, name, user.CreatedAt)
	}

	logging.FromContext(ctx, logger).Info("User registered successfully", zap.Any("user_id", user.ID), zap.Any("isFirstAdmin", in.IsFirstAdmin))
	s.Metrics.RecordRegistration(ctx, telemetry.ProviderCredentials, telemetry.AuthSuccess)
	// The registration signs the account in, as the automatic sign-in after
	// it did, so the login counter keeps counting it.
	s.Metrics.RecordLogin(ctx, telemetry.ProviderCredentials, telemetry.AuthSuccess, "")
	return usecase.Ok(Registered{
		Identity:             Identity{UserID: user.ID, MustChangePassword: user.MustChangePassword},
		RequiresVerification: !in.IsFirstAdmin,
	})
}

// createAccount returns the new account, or nil and the result to answer.
func (s *Service) createAccount(ctx context.Context, email string, in RegisterInput) (*users.User, usecase.Result[Registered]) {
	logger := s.Logger(moduleRegister)
	failed := func(err error) (*users.User, usecase.Result[Registered]) {
		logging.FromContext(ctx, logger).Error("Registration error", zap.Error(err))
		s.Metrics.RecordRegistration(ctx, telemetry.ProviderCredentials, telemetry.AuthFailure)
		return nil, usecase.Failed[Registered](registrationFailedMessage)
	}

	existing, err := s.Users.FindByEmail(ctx, email)
	if err != nil {
		return failed(err)
	}
	if existing != nil {
		logging.FromContext(ctx, logger).Warn("Registration failed: user already exists")
		return nil, usecase.Invalid[Registered](auth.EmailTakenMessage)
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return failed(err)
	}
	account := userstore.NewAccount{
		Email: email, PasswordHash: &hash, Role: users.RoleTenant, Status: users.StatusPending,
		AuthMethod: users.AuthCredentials, Now: s.now(),
	}
	if in.Name != "" {
		account.Name = &in.Name
	}
	var user *users.User
	if in.IsFirstAdmin {
		account.Role, account.Status, account.EmailVerified = users.RoleAdmin, users.StatusApproved, true
		user, err = s.Users.CreateFirstAdmin(ctx, account)
	} else {
		user, err = s.Users.Create(ctx, account)
	}
	if err != nil {
		return failed(err)
	}
	if user == nil {
		if in.IsFirstAdmin {
			logging.FromContext(ctx, logger).Warn("Attempted first admin registration but admin already exists")
			return nil, usecase.Invalid[Registered](adminExistsMessage)
		}
		logging.FromContext(ctx, logger).Warn("Registration failed: email taken during insert")
		return nil, usecase.Invalid[Registered](auth.EmailTakenMessage)
	}
	return user, usecase.Result[Registered]{}
}
