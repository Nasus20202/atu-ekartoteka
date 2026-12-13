package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var now = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

func newUser(t *testing.T, db *database.DB, id, method string) {
	t.Helper()
	_, err := db.Writer().Exec(context.Background(),
		`INSERT INTO "User" (id, email, password, "authMethod", "updatedAt") VALUES ($1, $1 || '@example.com', 'old', $2::"AuthMethod", now())`, id, method)
	require.NoError(t, err)
}

func userColumn(t *testing.T, db *database.DB, id, column string) any {
	t.Helper()
	var value any
	err := db.Writer().QueryRow(context.Background(), `SELECT "`+column+`" FROM "User" WHERE id = $1`, id).Scan(&value)
	require.NoError(t, err)
	return value
}

func TestVerificationLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u1", "CREDENTIALS")

	first, err := s.CreateVerification(ctx, "u1", "hash-1", now.Add(24*time.Hour), now.Add(-10*time.Minute))
	require.NoError(t, err)
	second, _ := s.CreateVerification(ctx, "u1", "hash-2", now.Add(24*time.Hour), now)

	recent, _ := s.FindRecentVerification(ctx, "u1", now.Add(-5*time.Minute))
	assert.NotNil(t, recent, "recent = %+v", recent)
	assert.Equal(t, second.ID, recent.ID, "recent = %+v", recent)
	none, _ := s.FindRecentVerification(ctx, "u1", now.Add(time.Minute))
	assert.Nil(t, none, "nothing that recent: %+v", none)
	found, _ := s.FindVerificationByCode(ctx, "hash-1")
	assert.NotNil(t, found, "by code = %+v", found)
	assert.Equal(t, first.ID, found.ID, "by code = %+v", found)
	assert.Equal(t, "u1", found.UserID, "by code = %+v", found)

	err = s.DeleteOtherVerifications(ctx, "u1", second.ID)
	require.NoError(t, err)
	gone, _ := s.FindVerificationByCode(ctx, "hash-1")
	assert.Nil(t, gone, "the superseded code was kept")

	ok, err := s.VerifyEmail(ctx, "u1", second.ID, now)
	require.True(t, ok, "verify: %v %v", ok, err)
	require.NoError(t, err, "verify: %v %v", ok, err)
	require.Equal(t, true, userColumn(t, db, "u1", "emailVerified"), "verify: %v %v", ok, err)
	// The same code once more is a concurrent consumption.
	again, err := s.VerifyEmail(ctx, "u1", second.ID, now)
	assert.False(t, again, "second consumption: %v %v", again, err)
	require.NoError(t, err, "second consumption: %v %v", again, err)

	// Used and expired codes are cleaned up, valid ones stay.
	_, _ = s.CreateVerification(ctx, "u1", "expired", now.Add(-time.Second), now)
	_, _ = s.CreateVerification(ctx, "u1", "valid", now.Add(time.Hour), now)
	count, err := s.DeleteExpiredVerifications(ctx, now)
	assert.Equal(t, int64(2), count, "cleanup removed %d: %v", count, err)
	require.NoError(t, err, "cleanup removed %d: %v", count, err)
	kept, _ := s.FindVerificationByCode(ctx, "valid")
	assert.NotNil(t, kept, "a valid code was removed")
}

func TestPasswordResetLifecycle(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u1", "CREDENTIALS")
	newUser(t, db, "g1", "GOOGLE")

	err := s.ReplacePasswordReset(ctx, "u1", "old-token", now.Add(time.Hour), now)
	require.NoError(t, err)
	err = s.ReplacePasswordReset(ctx, "u1", "new-token", now.Add(time.Hour), now)
	require.NoError(t, err)
	revoked, _ := s.FindPasswordReset(ctx, "old-token")
	assert.Nil(t, revoked, "the earlier token was not revoked")
	reset, _ := s.FindPasswordReset(ctx, "new-token")
	require.NotNil(t, reset, "reset = %+v", reset)
	require.Equal(t, "u1", reset.UserID, "reset = %+v", reset)
	require.NotNil(t, reset.AuthMethod, "reset = %+v", reset)
	require.Equal(t, auth.MethodCredentials, *reset.AuthMethod, "reset = %+v", reset)

	// An expired token cannot be consumed even when the lookup said it was fine.
	ok, _ := s.ResetPassword(ctx, "u1", "hash", reset.ID, now.Add(2*time.Hour))
	assert.False(t, ok, "an expired token was consumed")
	ok, err = s.ResetPassword(ctx, "u1", "hash", reset.ID, now)
	require.True(t, ok, "reset: %v %v", ok, err)
	require.NoError(t, err, "reset: %v %v", ok, err)
	require.Equal(t, "hash", userColumn(t, db, "u1", "password"), "reset: %v %v", ok, err)
	again, _ := s.ResetPassword(ctx, "u1", "other", reset.ID, now)
	assert.False(t, again, "a replay overwrote the password")
	assert.Equal(t, "hash", userColumn(t, db, "u1", "password"), "a replay overwrote the password")

	_ = s.ReplacePasswordReset(ctx, "g1", "google-token", now.Add(time.Hour), now)
	google, _ := s.FindPasswordReset(ctx, "google-token")
	assert.NotNil(t, google, "google = %+v", google)
	assert.Equal(t, auth.MethodGoogle, *google.AuthMethod, "google = %+v", google)
	count, _ := s.DeleteExpiredPasswordResets(ctx, now)
	assert.Equal(t, int64(1), count, "cleanup removed %d, want the used one", count)
}

func TestDeleteVerificationRemovesOneCode(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx := context.Background()
	newUser(t, db, "u-del", "CREDENTIALS")

	created, err := s.CreateVerification(ctx, "u-del", "hash-del", now.Add(24*time.Hour), now)
	require.NoError(t, err)
	err = s.DeleteVerification(ctx, created.ID)
	require.NoError(t, err)
	found, err := s.FindVerificationByCode(ctx, "hash-del")
	require.NoError(t, err, "after delete = %+v %v", found, err)
	assert.Nil(t, found, "after delete = %+v %v", found, err)
	// Deleting again (or a missing id) is not an error.
	err = s.DeleteVerification(ctx, created.ID)
	require.NoError(t, err, "second delete = %v", err)
}

func TestTokenStoreCancelledPaths(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewTokens(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := s.ReplacePasswordReset(ctx, "u1", "hash", now.Add(time.Hour), now)
	require.Error(t, err, "cancelled replace must fail")
	_, err = s.FindPasswordReset(ctx, "hash")
	require.Error(t, err, "cancelled find must fail")
	_, err = s.FindVerificationByCode(ctx, "hash")
	require.Error(t, err, "cancelled find verification must fail")
}
