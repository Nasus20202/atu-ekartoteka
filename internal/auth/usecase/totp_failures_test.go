package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// errStore is the injected store failure.
var errStore = errors.New("store failure")

// failingTotpUsers delegates to the real store but fails the selected methods,
// so a flow can be failed after its earlier steps succeeded.
type failingTotpUsers struct {
	usecase.Users
	failSetTotpPending         bool
	failConfirmTotpWithCodes   bool
	failDisableTotpWithCleanup bool
	failReplaceRecoveryCodes   bool
}

func (f *failingTotpUsers) SetTotpPending(ctx context.Context, id, encryptedSecret string, now time.Time) (*users.User, error) {
	if f.failSetTotpPending {
		return nil, errStore
	}
	return f.Users.SetTotpPending(ctx, id, encryptedSecret, now)
}

func (f *failingTotpUsers) ConfirmTotpWithCodes(ctx context.Context, id string, codeHashes []string, now time.Time) (*users.User, error) {
	if f.failConfirmTotpWithCodes {
		return nil, errStore
	}
	return f.Users.ConfirmTotpWithCodes(ctx, id, codeHashes, now)
}

func (f *failingTotpUsers) DisableTotpWithCleanup(ctx context.Context, id string, now time.Time) (*users.User, error) {
	if f.failDisableTotpWithCleanup {
		return nil, errStore
	}
	return f.Users.DisableTotpWithCleanup(ctx, id, now)
}

func (f *failingTotpUsers) ReplaceRecoveryCodes(ctx context.Context, userID string, codeHashes []string, now time.Time) error {
	if f.failReplaceRecoveryCodes {
		return errStore
	}
	return f.Users.ReplaceRecoveryCodes(ctx, userID, codeHashes, now)
}

// withUsers returns a copy of the environment's service using the given store.
func withUsers(e *env, store usecase.Users) *usecase.Service {
	svc := *e.Service
	svc.Users = store
	return &svc
}

// enableTotpForUser creates an account with 2FA fully enabled.
func enableTotpForUser(t *testing.T, e *env) (string, string) {
	t.Helper()
	id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
	setup := e.SetupTotp(context.Background(), id)
	require.True(t, setup.OK, "setup = %+v", setup)
	confirm := e.ConfirmTotp(context.Background(), id,
		validTotpCode(t, setup.Data.Secret, e.now), setup.Data.RecoveryCodes)
	require.True(t, confirm.OK, "confirm = %+v", confirm)
	return id, setup.Data.Secret
}

func TestTotpFlowsFailOnCancelledContext(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	ctx, cancel := cancelledCtx()
	defer cancel()
	id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)

	r := e.SetupTotp(ctx, id)
	assert.False(t, r.OK, "setup cancelled = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code)
	assert.Equal(t, "Failed to set up two-factor authentication", r.Message)

	r2 := e.ConfirmTotp(ctx, id, "123456", []string{"AAAA-BBBB-CCCC"})
	assert.False(t, r2.OK, "confirm cancelled = %+v", r2)
	assert.Equal(t, sharedusecase.CodeFailed, r2.Code)
	assert.Equal(t, "Failed to confirm two-factor authentication", r2.Message)

	// A failed lookup reads as an invalid code, never as a success.
	r3 := e.DisableTotp(ctx, id, "123456")
	assert.False(t, r3.OK, "disable cancelled = %+v", r3)
	assert.Equal(t, sharedusecase.CodeInvalid, r3.Code)
	assert.Equal(t, "Invalid authentication code", r3.Message)

	r4 := e.RegenerateRecoveryCodes(ctx, id, "123456")
	assert.False(t, r4.OK, "regenerate cancelled = %+v", r4)
	assert.Equal(t, sharedusecase.CodeInvalid, r4.Code)
	assert.Equal(t, "Invalid authentication code", r4.Message)
}

func TestConfirmTotpUnknownUser(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)

	r := e.ConfirmTotp(context.Background(), "deleted", "123456", []string{"AAAA-BBBB-CCCC"})
	assert.False(t, r.OK)
	assert.Equal(t, sharedusecase.CodeNotFound, r.Code)
	assert.Equal(t, "User not found", r.Message)
}

func TestSetupTotpWithInvalidEncryptionKey(t *testing.T) {
	t.Parallel()
	e := newEnv(t, false)
	id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
	svc := *e.Service
	svc.TotpEncryptionKey = "not-valid-base64!!!"

	r := svc.SetupTotp(context.Background(), id)
	assert.False(t, r.OK)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code)
	assert.Equal(t, "Failed to set up two-factor authentication", r.Message)
}

func TestTotpWithUndecryptableSecret(t *testing.T) {
	t.Parallel()

	t.Run("confirm fails when the pending secret cannot be decrypted", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		_, err := e.db.Writer().Exec(context.Background(),
			`UPDATE "User" SET "totpStatus" = 'PENDING', "totpSecret" = 'corrupted' WHERE id = $1`, id)
		require.NoError(t, err)

		r := e.ConfirmTotp(context.Background(), id, "123456", []string{"AAAA-BBBB-CCCC"})
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code)
		assert.Equal(t, "Failed to confirm two-factor authentication", r.Message)
	})

	t.Run("disable and regenerate read an undecryptable secret as an invalid code", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		_, err := e.db.Writer().Exec(context.Background(),
			`UPDATE "User" SET "totpStatus" = 'ENABLED', "totpSecret" = 'corrupted' WHERE id = $1`, id)
		require.NoError(t, err)

		r := e.DisableTotp(context.Background(), id, "123456")
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeInvalid, r.Code)
		assert.Equal(t, "Invalid authentication code", r.Message)

		r2 := e.RegenerateRecoveryCodes(context.Background(), id, "123456")
		assert.False(t, r2.OK)
		assert.Equal(t, sharedusecase.CodeInvalid, r2.Code)
		assert.Equal(t, "Invalid authentication code", r2.Message)

		// Nothing was written.
		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "ENABLED", status)
	})
}

func TestTotpStoreFailures(t *testing.T) {
	t.Parallel()

	t.Run("setup fails when the pending enrollment cannot be stored", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		svc := withUsers(e, &failingTotpUsers{Users: e.Users, failSetTotpPending: true})

		r := svc.SetupTotp(context.Background(), id)
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code)
		assert.Equal(t, "Failed to set up two-factor authentication", r.Message)
	})

	t.Run("confirm fails when the enrollment cannot be stored", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)
		svc := withUsers(e, &failingTotpUsers{Users: e.Users, failConfirmTotpWithCodes: true})

		r := svc.ConfirmTotp(context.Background(), id,
			validTotpCode(t, setup.Data.Secret, e.now), setup.Data.RecoveryCodes)
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code)
		assert.Equal(t, "Failed to confirm two-factor authentication", r.Message)

		// The enrollment stays pending and no recovery codes were stored.
		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "PENDING", status)
		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 0, codeCount)
	})

	t.Run("disable fails when the cleanup cannot be stored", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret := enableTotpForUser(t, e)
		svc := withUsers(e, &failingTotpUsers{Users: e.Users, failDisableTotpWithCleanup: true})

		r := svc.DisableTotp(context.Background(), id, validTotpCode(t, secret, e.now))
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code)
		assert.Equal(t, "Failed to disable two-factor authentication", r.Message)

		// 2FA stays enabled with its recovery codes intact.
		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "ENABLED", status)
		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 10, codeCount)
	})

	t.Run("regenerate fails when the new codes cannot be stored", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret := enableTotpForUser(t, e)
		svc := withUsers(e, &failingTotpUsers{Users: e.Users, failReplaceRecoveryCodes: true})

		r := svc.RegenerateRecoveryCodes(context.Background(), id, validTotpCode(t, secret, e.now))
		assert.False(t, r.OK)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code)

		// The previous codes are still there.
		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 10, codeCount)
	})
}
