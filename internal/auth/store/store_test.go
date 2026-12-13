package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var now = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func newUser(t *testing.T, db *database.DB, id, method string) {
	t.Helper()
	_, err := db.Writer().Exec(context.Background(),
		`INSERT INTO "User" (id, email, password, "authMethod", "updatedAt") VALUES ($1, $1 || '@example.com', 'old', $2::"AuthMethod", now())`, id, method)
	if err != nil {
		t.Fatal(err)
	}
}

func userColumn(t *testing.T, db *database.DB, id, column string) any {
	t.Helper()
	var value any
	if err := db.Writer().QueryRow(context.Background(), `SELECT "`+column+`" FROM "User" WHERE id = $1`, id).Scan(&value); err != nil {
		t.Fatal(err)
	}
	return value
}

func TestVerificationLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u1", "CREDENTIALS")

	first, err := s.CreateVerification(ctx, "u1", "hash-1", now.Add(24*time.Hour), now.Add(-10*time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	second, _ := s.CreateVerification(ctx, "u1", "hash-2", now.Add(24*time.Hour), now)

	if recent, _ := s.FindRecentVerification(ctx, "u1", now.Add(-5*time.Minute)); recent == nil || recent.ID != second.ID {
		t.Errorf("recent = %+v", recent)
	}
	if none, _ := s.FindRecentVerification(ctx, "u1", now.Add(time.Minute)); none != nil {
		t.Errorf("nothing that recent: %+v", none)
	}
	if found, _ := s.FindVerificationByCode(ctx, "hash-1"); found == nil || found.ID != first.ID || found.UserID != "u1" {
		t.Errorf("by code = %+v", found)
	}

	if err := s.DeleteOtherVerifications(ctx, "u1", second.ID); err != nil {
		t.Fatal(err)
	}
	if gone, _ := s.FindVerificationByCode(ctx, "hash-1"); gone != nil {
		t.Error("the superseded code was kept")
	}

	ok, err := s.VerifyEmail(ctx, "u1", second.ID, now)
	if !ok || err != nil || userColumn(t, db, "u1", "emailVerified") != true {
		t.Fatalf("verify: %v %v", ok, err)
	}
	// The same code once more is a concurrent consumption.
	if again, err := s.VerifyEmail(ctx, "u1", second.ID, now); again || err != nil {
		t.Errorf("second consumption: %v %v", again, err)
	}

	// Used and expired codes are cleaned up, valid ones stay.
	_, _ = s.CreateVerification(ctx, "u1", "expired", now.Add(-time.Second), now)
	_, _ = s.CreateVerification(ctx, "u1", "valid", now.Add(time.Hour), now)
	if count, err := s.DeleteExpiredVerifications(ctx, now); count != 2 || err != nil {
		t.Errorf("cleanup removed %d: %v", count, err)
	}
	if kept, _ := s.FindVerificationByCode(ctx, "valid"); kept == nil {
		t.Error("a valid code was removed")
	}
}

func TestPasswordResetLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u1", "CREDENTIALS")
	newUser(t, db, "g1", "GOOGLE")

	if err := s.ReplacePasswordReset(ctx, "u1", "old-token", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if err := s.ReplacePasswordReset(ctx, "u1", "new-token", now.Add(time.Hour), now); err != nil {
		t.Fatal(err)
	}
	if revoked, _ := s.FindPasswordReset(ctx, "old-token"); revoked != nil {
		t.Error("the earlier token was not revoked")
	}
	reset, _ := s.FindPasswordReset(ctx, "new-token")
	if reset == nil || reset.UserID != "u1" || reset.AuthMethod == nil || *reset.AuthMethod != auth.MethodCredentials {
		t.Fatalf("reset = %+v", reset)
	}

	// An expired token cannot be consumed even when the lookup said it was fine.
	if ok, _ := s.ResetPassword(ctx, "u1", "hash", reset.ID, now.Add(2*time.Hour)); ok {
		t.Error("an expired token was consumed")
	}
	ok, err := s.ResetPassword(ctx, "u1", "hash", reset.ID, now)
	if !ok || err != nil || userColumn(t, db, "u1", "password") != "hash" {
		t.Fatalf("reset: %v %v", ok, err)
	}
	if again, _ := s.ResetPassword(ctx, "u1", "other", reset.ID, now); again || userColumn(t, db, "u1", "password") != "hash" {
		t.Error("a replay overwrote the password")
	}

	_ = s.ReplacePasswordReset(ctx, "g1", "google-token", now.Add(time.Hour), now)
	if google, _ := s.FindPasswordReset(ctx, "google-token"); google == nil || *google.AuthMethod != auth.MethodGoogle {
		t.Errorf("google = %+v", google)
	}
	if count, _ := s.DeleteExpiredPasswordResets(ctx, now); count != 1 {
		t.Errorf("cleanup removed %d, want the used one", count)
	}
}

func TestDeleteVerificationRemovesOneCode(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u-del", "CREDENTIALS")

	created, err := s.CreateVerification(ctx, "u-del", "hash-del", now.Add(24*time.Hour), now)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteVerification(ctx, created.ID); err != nil {
		t.Fatal(err)
	}
	if found, err := s.FindVerificationByCode(ctx, "hash-del"); err != nil || found != nil {
		t.Errorf("after delete = %+v %v", found, err)
	}
	// Deleting again (or a missing id) is not an error.
	if err := s.DeleteVerification(ctx, created.ID); err != nil {
		t.Errorf("second delete = %v", err)
	}
}

func TestTokenStoreCancelledPaths(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.ReplacePasswordReset(ctx, "u1", "hash", now.Add(time.Hour), now); err == nil {
		t.Error("cancelled replace must fail")
	}
	if _, err := s.FindPasswordReset(ctx, "hash"); err == nil {
		t.Error("cancelled find must fail")
	}
	if _, err := s.FindVerificationByCode(ctx, "hash"); err == nil {
		t.Error("cancelled find verification must fail")
	}
}
