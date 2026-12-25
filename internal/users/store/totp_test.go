package store_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestFindTotpFields(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	missing, err := s.FindTotpFields(ctx, "nope")
	require.NoError(t, err)
	assert.Nil(t, missing, "missing account: %+v", missing)

	created, err := s.Create(ctx, tenant("totp-fields@example.com"))
	require.NoError(t, err)
	require.NotNil(t, created)

	fields, err := s.FindTotpFields(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, fields)
	assert.Equal(t, users.TotpDisabled, fields.Status, "fields = %+v", fields)
	assert.Nil(t, fields.Secret, "fields = %+v", fields)

	updated, err := s.SetTotpPending(ctx, created.ID, "encrypted-secret", now)
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, users.TotpPending, updated.TotpStatus, "updated = %+v", updated)

	fields, err = s.FindTotpFields(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, fields)
	assert.Equal(t, users.TotpPending, fields.Status, "fields = %+v", fields)
	require.NotNil(t, fields.Secret, "fields = %+v", fields)
	assert.Equal(t, "encrypted-secret", *fields.Secret, "fields = %+v", fields)
}

func TestSetTotpPendingMissingAccount(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	updated, err := s.SetTotpPending(context.Background(), "nope", "secret", now)
	require.NoError(t, err)
	assert.Nil(t, updated, "updated = %+v", updated)
}

func TestConfirmTotpWithCodes(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	created, err := s.Create(ctx, tenant("totp-confirm@example.com"))
	require.NoError(t, err)
	require.NotNil(t, created)

	// Confirming without a pending enrollment leaves the account untouched.
	untouched, err := s.ConfirmTotpWithCodes(ctx, created.ID, []string{"hash-1"}, now)
	require.NoError(t, err)
	assert.Nil(t, untouched, "untouched = %+v", untouched)
	codes, err := s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	assert.Empty(t, codes, "codes = %+v", codes)

	_, err = s.SetTotpPending(ctx, created.ID, "encrypted-secret", now)
	require.NoError(t, err)

	confirmed, err := s.ConfirmTotpWithCodes(ctx, created.ID, []string{"hash-1", "hash-2"}, now)
	require.NoError(t, err)
	require.NotNil(t, confirmed, "confirmed = %+v", confirmed)
	assert.Equal(t, users.TotpEnabled, confirmed.TotpStatus, "confirmed = %+v", confirmed)

	codes, err = s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, codes, 2, "codes = %+v", codes)
	assert.Equal(t, "hash-1", codes[0].CodeHash, "codes = %+v", codes)
	assert.Equal(t, "hash-2", codes[1].CodeHash, "codes = %+v", codes)

	// Confirming an already enabled account is a no-op, not an error.
	again, err := s.ConfirmTotpWithCodes(ctx, created.ID, []string{"hash-3"}, now)
	require.NoError(t, err)
	assert.Nil(t, again, "again = %+v", again)
	codes, err = s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	assert.Len(t, codes, 2, "codes = %+v", codes)
}

func TestConfirmTotpWithCodesMissingAccount(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	updated, err := s.ConfirmTotpWithCodes(context.Background(), "nope", []string{"hash"}, now)
	require.NoError(t, err)
	assert.Nil(t, updated, "updated = %+v", updated)
}

func TestMarkRecoveryCodeUsed(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	created, err := s.Create(ctx, tenant("totp-mark@example.com"))
	require.NoError(t, err)
	require.NotNil(t, created)
	_, err = s.SetTotpPending(ctx, created.ID, "encrypted-secret", now)
	require.NoError(t, err)
	_, err = s.ConfirmTotpWithCodes(ctx, created.ID, []string{"hash-1", "hash-2"}, now)
	require.NoError(t, err)

	codes, err := s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, codes, 2)

	used, err := s.MarkRecoveryCodeUsed(ctx, codes[0].ID, now)
	require.NoError(t, err)
	assert.True(t, used, "first consumption should mark the code used")

	// A second consumption of the same code is a lost race, not an error.
	used, err = s.MarkRecoveryCodeUsed(ctx, codes[0].ID, now)
	require.NoError(t, err)
	assert.False(t, used, "second consumption should report false")

	remaining, err := s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, remaining, 1, "remaining = %+v", remaining)
	assert.Equal(t, codes[1].ID, remaining[0].ID, "remaining = %+v", remaining)
}

func TestDisableTotpWithCleanup(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	created, err := s.Create(ctx, tenant("totp-disable@example.com"))
	require.NoError(t, err)
	require.NotNil(t, created)
	_, err = s.SetTotpPending(ctx, created.ID, "encrypted-secret", now)
	require.NoError(t, err)
	_, err = s.ConfirmTotpWithCodes(ctx, created.ID, []string{"hash-1"}, now)
	require.NoError(t, err)

	disabled, err := s.DisableTotpWithCleanup(ctx, created.ID, now)
	require.NoError(t, err)
	require.NotNil(t, disabled, "disabled = %+v", disabled)
	assert.Equal(t, users.TotpDisabled, disabled.TotpStatus, "disabled = %+v", disabled)
	assert.Nil(t, disabled.TotpSecret, "disabled = %+v", disabled)

	codes, err := s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	assert.Empty(t, codes, "codes = %+v", codes)

	fields, err := s.FindTotpFields(ctx, created.ID)
	require.NoError(t, err)
	require.NotNil(t, fields)
	assert.Equal(t, users.TotpDisabled, fields.Status, "fields = %+v", fields)
	assert.Nil(t, fields.Secret, "fields = %+v", fields)
}

func TestDisableTotpWithCleanupMissingAccount(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	updated, err := s.DisableTotpWithCleanup(context.Background(), "nope", now)
	require.NoError(t, err)
	assert.Nil(t, updated, "updated = %+v", updated)
}

func TestReplaceRecoveryCodes(t *testing.T) {
	s := store.NewUsers(dbtest.New(t).DB)
	ctx := context.Background()

	created, err := s.Create(ctx, tenant("totp-replace@example.com"))
	require.NoError(t, err)
	require.NotNil(t, created)
	_, err = s.SetTotpPending(ctx, created.ID, "encrypted-secret", now)
	require.NoError(t, err)
	_, err = s.ConfirmTotpWithCodes(ctx, created.ID, []string{"old-1", "old-2"}, now)
	require.NoError(t, err)

	err = s.ReplaceRecoveryCodes(ctx, created.ID, []string{"new-1"}, now)
	require.NoError(t, err)

	codes, err := s.FindUnusedRecoveryCodes(ctx, created.ID)
	require.NoError(t, err)
	require.Len(t, codes, 1, "codes = %+v", codes)
	assert.Equal(t, "new-1", codes[0].CodeHash, "codes = %+v", codes)
}
