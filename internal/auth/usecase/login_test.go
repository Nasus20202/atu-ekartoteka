package usecase_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"

	"github.com/stretchr/testify/require"
)

func TestLogin(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		turnstile bool
		in        usecase.LoginInput
		result    usecase.LoginResult
		metric    string
	}{
		{"success, any casing", false, usecase.LoginInput{Email: " User@Example.com", Password: password}, usecase.LoginSuccess, "login credentials success "},
		{"wrong password", false, usecase.LoginInput{Email: "user@example.com", Password: "nope"}, usecase.LoginRefused, "login credentials failure invalid_credentials"},
		{"unknown account", false, usecase.LoginInput{Email: "who@example.com", Password: password}, usecase.LoginRefused, "login credentials failure user_not_found"},
		{"Google account", false, usecase.LoginInput{Email: "g@example.com", Password: password}, usecase.LoginRefused, "login credentials failure no_password"},
		{"missing password", false, usecase.LoginInput{Email: "user@example.com"}, usecase.LoginRefused, ""},
		{"missing Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password}, usecase.LoginRefused, "login credentials failure missing_turnstile"},
		{"invalid Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password, TurnstileToken: "bad"}, usecase.LoginRefused, "login credentials failure invalid_turnstile"},
		{"valid Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password, TurnstileToken: "valid"}, usecase.LoginSuccess, "login credentials success "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, c.turnstile)
			id := e.addUser(t, "user@example.com", password, "TENANT", "CREDENTIALS", true)
			e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)
			identity, result, err := e.Login(context.Background(), c.in)
			require.NoError(t, err, "result = %v, err = %v", result, err)
			require.Equal(t, c.result, result, "result = %v, err = %v", result, err)
			assert.False(t, result == usecase.LoginSuccess && (identity.UserID != id || !identity.MustChangePassword), "identity = %+v", identity)
			got := e.metrics.String()
			assert.Equal(t, c.metric, got, "metrics = %q, want %q", got, c.metric)
			e.assertLogsOmit(t, "user@example.com", "who@example.com", password)
		})
	}
}

func TestSessionRefreshAndAdminAccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	tenant := e.addUser(t, "t@example.com", password, "TENANT", "CREDENTIALS", true)
	admin := e.addUser(t, "a@example.com", password, "ADMIN", "CREDENTIALS", false)

	identity, ok, err := e.RefreshSession(ctx, tenant)
	assert.True(t, ok, "refresh = %+v %v %v", identity, ok, err)
	require.NoError(t, err, "refresh = %+v %v %v", identity, ok, err)
	assert.True(t, identity.MustChangePassword, "refresh = %+v %v %v", identity, ok, err)
	_, ok, _ = e.RefreshSession(ctx, "deleted")
	assert.False(t, ok, "a deleted account kept its session")
	yes, _ := e.HasAdminAccess(ctx, admin)
	assert.True(t, yes, "an approved admin was refused")
	yes, _ = e.HasAdminAccess(ctx, tenant)
	assert.False(t, yes, "a tenant was let in")
	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET status = 'PENDING' WHERE id = $1`, admin)
	yes, _ = e.HasAdminAccess(ctx, admin)
	assert.False(t, yes, "a pending admin was let in")
	yes, err = e.HasAdminAccess(ctx, "deleted")
	assert.False(t, yes, "deleted account: %v %v", yes, err)
	require.NoError(t, err, "deleted account: %v %v", yes, err)

	me, _ := e.FindMe(ctx, tenant)
	assert.NotNil(t, me, "me = %+v", me)
	assert.Equal(t, "t@example.com", me.Email, "me = %+v", me)
	assert.EqualValues(t, "TENANT", me.Role, "me = %+v", me)
	assert.True(t, me.MustChangePassword, "me = %+v", me)
	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET "authMethod" = NULL WHERE id = $1`, admin)
	me, _ = e.FindMe(ctx, admin)
	assert.NotNil(t, me, "an account without a method signs in with credentials: %+v", me)
	assert.Equal(t, users.AuthCredentials, me.AuthMethod, "an account without a method signs in with credentials: %+v", me)
	gone, err := e.FindMe(ctx, "deleted")
	assert.Nil(t, gone, "deleted me = %+v %v", gone, err)
	require.NoError(t, err, "deleted me = %+v %v", gone, err)
}

func TestGoogleSignIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx := context.Background()
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)
	existing := e.addUser(t, "old@example.com", password, "TENANT", "CREDENTIALS", false)
	no, yes := false, true

	_, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "x@example.com", EmailVerified: &no})
	require.False(t, ok, "an unverified Google email was signed in")
	identity, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "Old@Example.com", EmailVerified: &yes})
	assert.True(t, ok, "existing = %+v %v", identity, ok)
	assert.Equal(t, existing, identity.UserID, "existing = %+v %v", identity, ok)
	created, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "new@example.com"})
	require.True(t, ok, "new = %+v %v", created, ok)
	require.NotEmpty(t, created.UserID, "new = %+v %v", created, ok)
	row := e.column(t, `SELECT role || ' ' || status || ' ' || "emailVerified" || ' ' || "authMethod" || ' ' || (password IS NULL) FROM "User" WHERE id = $1`, created.UserID)
	assert.Equal(t, "TENANT PENDING true GOOGLE true", row, "stored = %v", row)
	notices := e.mail.of("admin")
	assert.Len(t, notices, 1, "notices = %+v", notices)
	assert.Equal(t, "Nie podano imienia", notices[0].name, "notices = %+v", notices)
	want := "login google failure google_email_unverified; login google success ; registration google success; login google success "
	got := e.metrics.String()
	assert.Equal(t, want, got, "metrics = %q", got)
}
