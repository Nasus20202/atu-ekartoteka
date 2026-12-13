package usecase_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

func TestLogin(t *testing.T) {
	cases := []struct {
		name      string
		turnstile bool
		in        usecase.LoginInput
		ok        bool
		metric    string
	}{
		{"success, any casing", false, usecase.LoginInput{Email: " User@Example.com", Password: password}, true, "login credentials success "},
		{"wrong password", false, usecase.LoginInput{Email: "user@example.com", Password: "nope"}, false, "login credentials failure invalid_credentials"},
		{"unknown account", false, usecase.LoginInput{Email: "who@example.com", Password: password}, false, "login credentials failure user_not_found"},
		{"Google account", false, usecase.LoginInput{Email: "g@example.com", Password: password}, false, "login credentials failure no_password"},
		{"missing password", false, usecase.LoginInput{Email: "user@example.com"}, false, ""},
		{"missing Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password}, false, "login credentials failure missing_turnstile"},
		{"invalid Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password, TurnstileToken: "bad"}, false, "login credentials failure invalid_turnstile"},
		{"valid Turnstile", true, usecase.LoginInput{Email: "user@example.com", Password: password, TurnstileToken: "valid"}, true, "login credentials success "},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, c.turnstile)
			id := e.addUser(t, "user@example.com", password, "TENANT", "CREDENTIALS", true)
			e.addUser(t, "g@example.com", "", "TENANT", "GOOGLE", false)
			identity, ok, err := e.Login(context.Background(), c.in)
			if err != nil || ok != c.ok {
				t.Fatalf("ok = %v, err = %v", ok, err)
			}
			if ok && (identity.UserID != id || !identity.MustChangePassword) {
				t.Errorf("identity = %+v", identity)
			}
			if got := e.metrics.String(); got != c.metric {
				t.Errorf("metrics = %q, want %q", got, c.metric)
			}
			e.assertLogsOmit(t, "user@example.com", "who@example.com", password)
		})
	}
}

func TestSessionRefreshAndAdminAccess(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	tenant := e.addUser(t, "t@example.com", password, "TENANT", "CREDENTIALS", true)
	admin := e.addUser(t, "a@example.com", password, "ADMIN", "CREDENTIALS", false)

	identity, ok, err := e.RefreshSession(ctx, tenant)
	if !ok || err != nil || !identity.MustChangePassword {
		t.Errorf("refresh = %+v %v %v", identity, ok, err)
	}
	if _, ok, _ := e.RefreshSession(ctx, "deleted"); ok {
		t.Error("a deleted account kept its session")
	}
	if yes, _ := e.HasAdminAccess(ctx, admin); !yes {
		t.Error("an approved admin was refused")
	}
	if yes, _ := e.HasAdminAccess(ctx, tenant); yes {
		t.Error("a tenant was let in")
	}
	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET status = 'PENDING' WHERE id = $1`, admin)
	if yes, _ := e.HasAdminAccess(ctx, admin); yes {
		t.Error("a pending admin was let in")
	}
	if yes, err := e.HasAdminAccess(ctx, "deleted"); yes || err != nil {
		t.Errorf("deleted account: %v %v", yes, err)
	}

	me, _ := e.FindMe(ctx, tenant)
	if me == nil || me.Email != "t@example.com" || me.Role != "TENANT" || !me.MustChangePassword {
		t.Errorf("me = %+v", me)
	}
	_, _ = e.db.Writer().Exec(ctx, `UPDATE "User" SET "authMethod" = NULL WHERE id = $1`, admin)
	if me, _ := e.FindMe(ctx, admin); me == nil || me.AuthMethod != users.AuthCredentials {
		t.Errorf("an account without a method signs in with credentials: %+v", me)
	}
	if gone, err := e.FindMe(ctx, "deleted"); gone != nil || err != nil {
		t.Errorf("deleted me = %+v %v", gone, err)
	}
}

func TestGoogleSignIn(t *testing.T) {
	e := newEnv(t, false)
	ctx := context.Background()
	e.addUser(t, "admin@example.com", password, "ADMIN", "CREDENTIALS", false)
	existing := e.addUser(t, "old@example.com", password, "TENANT", "CREDENTIALS", false)
	no, yes := false, true

	if _, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "x@example.com", EmailVerified: &no}); ok {
		t.Fatal("an unverified Google email was signed in")
	}
	identity, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "Old@Example.com", EmailVerified: &yes})
	if !ok || identity.UserID != existing {
		t.Errorf("existing = %+v %v", identity, ok)
	}
	created, ok := e.SignInWithGoogle(ctx, auth.GoogleIdentity{Email: "new@example.com"})
	if !ok || created.UserID == "" {
		t.Fatalf("new = %+v %v", created, ok)
	}
	row := e.column(t, `SELECT role || ' ' || status || ' ' || "emailVerified" || ' ' || "authMethod" || ' ' || (password IS NULL) FROM "User" WHERE id = $1`, created.UserID)
	if row != "TENANT PENDING true GOOGLE true" {
		t.Errorf("stored = %v", row)
	}
	if notices := e.mail.of("admin"); len(notices) != 1 || notices[0].name != "Nie podano imienia" {
		t.Errorf("notices = %+v", notices)
	}
	want := "login google failure google_email_unverified; login google success ; registration google success; login google success "
	if got := e.metrics.String(); got != want {
		t.Errorf("metrics = %q", got)
	}
}
