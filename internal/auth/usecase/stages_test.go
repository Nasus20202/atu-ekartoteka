package usecase_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	authstore "github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

var errStage = errors.New("stage failure")
var stageNow = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

type stageUsers struct {
	usecase.Users
	findByEmailUser *users.User
	findByEmailErr  error
	createErr       error
	createNil       bool
	byID            *users.User
	findByIDErr     error
	updateErr       error
	updateNil       bool
	adminsErr       error
}

func (f *stageUsers) FindByEmail(context.Context, string) (*users.User, error) {
	return f.findByEmailUser, f.findByEmailErr
}
func (f *stageUsers) FindByID(context.Context, string) (*users.User, error) {
	return f.byID, f.findByIDErr
}
func (f *stageUsers) Create(_ context.Context, account userstore.NewAccount) (*users.User, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	if f.createNil {
		return nil, nil
	}
	return &users.User{
		ID: "created-1", Email: account.Email, Name: account.Name, Role: account.Role,
		Status: account.Status, AuthMethod: &account.AuthMethod, CreatedAt: stageNow, UpdatedAt: stageNow,
	}, nil
}
func (f *stageUsers) CreateFirstAdmin(ctx context.Context, account userstore.NewAccount) (*users.User, error) {
	return f.Create(ctx, account)
}
func (f *stageUsers) UpdateProfile(context.Context, string, userstore.ProfileChange) (*users.User, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	if f.updateNil {
		return nil, nil
	}
	return f.byID, nil
}
func (f *stageUsers) FindAdminEmails(context.Context) ([]userstore.AdminRecipient, error) {
	return nil, f.adminsErr
}

type stageTokens struct {
	usecase.Tokens
	createVerificationErr error
	verification          *authstore.Verification
	findErr               error
	recentErr             error
	verifyOK              bool
	verifyErr             error
	deleteErr             error
	deleteOtherErr        error
	replaceErr            error
	reset                 *authstore.PasswordReset
	resetOK               bool
	resetErr              error
}

func (f *stageTokens) CreateVerification(context.Context, string, string, time.Time, time.Time) (authstore.Verification, error) {
	if f.createVerificationErr != nil {
		return authstore.Verification{}, f.createVerificationErr
	}
	return authstore.Verification{ID: "v-new", CreatedAt: stageNow}, nil
}
func (f *stageTokens) FindVerificationByCode(context.Context, string) (*authstore.Verification, error) {
	return f.verification, f.findErr
}
func (f *stageTokens) FindRecentVerification(context.Context, string, time.Time) (*authstore.Verification, error) {
	return nil, f.recentErr
}
func (f *stageTokens) VerifyEmail(context.Context, string, string, time.Time) (bool, error) {
	return f.verifyOK, f.verifyErr
}
func (f *stageTokens) DeleteVerification(context.Context, string) error { return f.deleteErr }
func (f *stageTokens) DeleteOtherVerifications(context.Context, string, string) error {
	return f.deleteOtherErr
}
func (f *stageTokens) ReplacePasswordReset(context.Context, string, string, time.Time, time.Time) error {
	return f.replaceErr
}
func (f *stageTokens) FindPasswordReset(context.Context, string) (*authstore.PasswordReset, error) {
	return f.reset, f.findErr
}
func (f *stageTokens) ResetPassword(context.Context, string, string, string, time.Time) (bool, error) {
	return f.resetOK, f.resetErr
}

type stageMailer struct {
	usecase.Mailer
	fail bool
}

func (m stageMailer) result() email.Result {
	if m.fail {
		return email.Result{OK: false, Reason: email.ReasonSendFailed}
	}
	return email.Result{OK: true, Delivery: email.DeliverySent}
}
func (m stageMailer) SendVerification(context.Context, string, string, string) email.Result {
	return m.result()
}
func (m stageMailer) SendPasswordReset(context.Context, string, string, string) email.Result {
	return m.result()
}
func (m stageMailer) SendNewUserNotificationToAdmin(context.Context, string, string, string, string) email.Result {
	return m.result()
}

type stageTurnstile struct{}

func (stageTurnstile) Enabled() bool { return false }
func (stageTurnstile) Verify(context.Context, string) bool {
	return true
}

func stageService(users *stageUsers, tokens *stageTokens, mail stageMailer) *usecase.Service {
	return &usecase.Service{
		Users:     users,
		Tokens:    tokens,
		Mail:      mail,
		Turnstile: stageTurnstile{},
		Metrics:   &fakeMetrics{},
		Logger:    func(string) *zap.Logger { return zap.NewNop() },
		Now:       func() time.Time { return stageNow },
		Later:     func(ctx context.Context, task func(context.Context)) { task(ctx) },
	}
}

func TestRegisterStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	input := usecase.RegisterInput{Email: "new@example.com", Password: "Secret123!"}

	svc := stageService(&stageUsers{findByEmailErr: errStage}, &stageTokens{}, stageMailer{})
	r := svc.Register(ctx, input)
	assert.False(t, r.OK, "find failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "find failure = %+v", r)

	svc = stageService(&stageUsers{createErr: errStage}, &stageTokens{}, stageMailer{})
	r = svc.Register(ctx, input)
	assert.False(t, r.OK, "create failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "create failure = %+v", r)

	svc = stageService(&stageUsers{createNil: true}, &stageTokens{}, stageMailer{})
	r = svc.Register(ctx, input)
	assert.False(t, r.OK, "create nil = %+v, want invalid (email taken)", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "create nil = %+v, want invalid (email taken)", r)

	adminInput := input
	adminInput.IsFirstAdmin = true
	svc = stageService(&stageUsers{createNil: true}, &stageTokens{}, stageMailer{})
	r = svc.Register(ctx, adminInput)
	assert.False(t, r.OK, "first admin nil = %+v, want invalid (admin exists)", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "first admin nil = %+v, want invalid (admin exists)", r)

	// A verification-store failure does not fail the registration.
	svc = stageService(&stageUsers{}, &stageTokens{createVerificationErr: errStage}, stageMailer{})
	r = svc.Register(ctx, input)
	assert.True(t, r.OK, "verification store failure = %+v, want ok", r)

	// A failing verification mail discards the unsent code; a failing
	// discard is logged only.
	svc = stageService(&stageUsers{}, &stageTokens{deleteErr: errStage}, stageMailer{fail: true})
	r = svc.Register(ctx, input)
	assert.True(t, r.OK, "mail failure = %+v, want ok", r)

	// Admin notification lookup failure does not fail the registration.
	svc = stageService(&stageUsers{adminsErr: errStage}, &stageTokens{}, stageMailer{})
	r = svc.Register(ctx, input)
	assert.True(t, r.OK, "admin lookup failure = %+v, want ok", r)
}

func TestVerificationStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	verification := &authstore.Verification{
		ID: "v1", UserID: "u1", ExpiresAt: stageNow.Add(time.Hour), CreatedAt: stageNow,
	}
	user := &users.User{ID: "u1", Email: "u@example.com", Role: users.RoleTenant, Status: users.StatusPending}

	// The atomic consume fails.
	svc := stageService(&stageUsers{}, &stageTokens{verification: verification, verifyErr: errStage}, stageMailer{})
	r := svc.VerifyEmail(ctx, "token")
	assert.False(t, r.OK, "verify store failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "verify store failure = %+v", r)
	// A concurrent request consumed the code first.
	svc = stageService(&stageUsers{}, &stageTokens{verification: verification}, stageMailer{})
	r = svc.VerifyEmail(ctx, "token")
	assert.False(t, r.OK, "verify consumed = %+v, want invalid", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "verify consumed = %+v, want invalid", r)

	// Resend: recent-code lookup, create and superseded-cleanup failures.
	svc = stageService(&stageUsers{byID: user}, &stageTokens{recentErr: errStage}, stageMailer{})
	r2 := svc.ResendVerification(ctx, "u1")
	assert.False(t, r2.OK, "recent failure = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "recent failure = %+v", r2)
	svc = stageService(&stageUsers{byID: user}, &stageTokens{createVerificationErr: errStage}, stageMailer{})
	r22 := svc.ResendVerification(ctx, "u1")
	assert.False(t, r22.OK, "create failure = %+v", r22)
	assert.Equal(t, sharedusecase.CodeFailed, r22.Code, "create failure = %+v", r22)
	svc = stageService(&stageUsers{byID: user}, &stageTokens{deleteOtherErr: errStage}, stageMailer{})
	r222 := svc.ResendVerification(ctx, "u1")
	assert.True(t, r222.OK, "cleanup failure = %+v, want ok (logged only)", r222)
}

func TestPasswordResetStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	user := &users.User{
		ID: "u1", Email: "u@example.com", Role: users.RoleTenant, Status: users.StatusApproved,
		AuthMethod: func() *users.AuthMethod { m := users.AuthCredentials; return &m }(),
	}
	reset := &authstore.PasswordReset{ID: "r1", UserID: "u1", ExpiresAt: stageNow.Add(time.Hour)}

	svc := stageService(&stageUsers{findByEmailUser: user}, &stageTokens{replaceErr: errStage}, stageMailer{})
	r := svc.RequestPasswordReset(ctx, "u@example.com", "")
	assert.False(t, r.OK, "replace failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "replace failure = %+v", r)

	svc = stageService(&stageUsers{}, &stageTokens{reset: reset, resetErr: errStage}, stageMailer{})
	r = svc.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "t", Password: "NewPassword1!"})
	assert.False(t, r.OK, "reset store failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "reset store failure = %+v", r)

	svc = stageService(&stageUsers{}, &stageTokens{reset: reset}, stageMailer{})
	r = svc.ResetPassword(ctx, usecase.ResetPasswordInput{Token: "t", Password: "NewPassword1!"})
	assert.False(t, r.OK, "reset consumed = %+v, want invalid", r)
	assert.Equal(t, sharedusecase.CodeInvalid, r.Code, "reset consumed = %+v, want invalid", r)
}

func TestProfileStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	user := &users.User{ID: "u1", Email: "u@example.com", Role: users.RoleTenant, Status: users.StatusApproved}
	changes := usecase.ProfileChanges{Name: json.RawMessage(`"Anna"`)}

	svc := stageService(&stageUsers{byID: user, updateErr: errStage}, &stageTokens{}, stageMailer{})
	r := svc.UpdateProfile(ctx, "u1", changes)
	assert.False(t, r.OK, "update failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "update failure = %+v", r)

	svc = stageService(&stageUsers{byID: user, updateNil: true}, &stageTokens{}, stageMailer{})
	r = svc.UpdateProfile(ctx, "u1", changes)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code, "vanished = %+v, want not-found", r)
}

func TestGoogleStageFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	verified := true
	identity := auth.GoogleIdentity{Email: "g@example.com", EmailVerified: &verified}

	svc := stageService(&stageUsers{findByEmailErr: errStage}, &stageTokens{}, stageMailer{})
	_, ok := svc.SignInWithGoogle(ctx, identity)
	assert.False(t, ok, "find failure must refuse the sign-in")

	svc = stageService(&stageUsers{createErr: errStage}, &stageTokens{}, stageMailer{})
	_, ok = svc.SignInWithGoogle(ctx, identity)
	assert.False(t, ok, "create failure must refuse the sign-in")

	svc = stageService(&stageUsers{createNil: true}, &stageTokens{}, stageMailer{})
	_, ok = svc.SignInWithGoogle(ctx, identity)
	assert.False(t, ok, "create nil must refuse the sign-in")
}
