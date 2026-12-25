package usecase_test

import (
	"context"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
)

// validTotpCode generates a current TOTP code for a base32 secret.
func validTotpCode(t *testing.T, secret string, now time.Time) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, now)
	require.NoError(t, err)
	return code
}

func TestSetupTotp(t *testing.T) {
	t.Parallel()

	t.Run("returns secret, provisioning URI and recovery codes", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)

		result := e.SetupTotp(context.Background(), id)
		require.True(t, result.OK, "result = %+v", result)
		assert.NotEmpty(t, result.Data.Secret)
		assert.Contains(t, result.Data.ProvisioningURI, "otpauth://totp/")
		assert.Len(t, result.Data.RecoveryCodes, 10)
	})

	t.Run("stores the secret as pending", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)

		result := e.SetupTotp(context.Background(), id)
		require.True(t, result.OK)

		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "PENDING", status)
	})

	t.Run("rejects when 2FA is already enabled", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		_, err := e.db.Writer().Exec(context.Background(),
			`UPDATE "User" SET "totpStatus" = 'ENABLED' WHERE id = $1`, id)
		require.NoError(t, err)

		result := e.SetupTotp(context.Background(), id)
		assert.False(t, result.OK)
		assert.Equal(t, "Two-factor authentication is already enabled", result.Message)
	})

	t.Run("not found for a deleted account", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		result := e.SetupTotp(context.Background(), "deleted")
		assert.False(t, result.OK)
	})
}

func TestConfirmTotp(t *testing.T) {
	t.Parallel()

	// setupPending creates a user with a pending TOTP enrollment and returns
	// the user id, the plaintext secret and the recovery codes.
	setupPending := func(t *testing.T, e *env) (string, string, []string) {
		t.Helper()
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		result := e.SetupTotp(context.Background(), id)
		require.True(t, result.OK, "setup = %+v", result)
		return id, result.Data.Secret, result.Data.RecoveryCodes
	}

	t.Run("valid code enables 2FA and stores recovery code hashes", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret, codes := setupPending(t, e)

		result := e.ConfirmTotp(context.Background(), id, validTotpCode(t, secret, e.now), codes)
		require.True(t, result.OK, "result = %+v", result)
		assert.Equal(t, codes, result.Data.RecoveryCodes)

		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "ENABLED", status)

		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 10, codeCount)
	})

	t.Run("stores only bcrypt hashes, never plaintext", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret, codes := setupPending(t, e)

		result := e.ConfirmTotp(context.Background(), id, validTotpCode(t, secret, e.now), codes)
		require.True(t, result.OK)

		for _, code := range codes {
			var hash string
			err := e.db.Writer().QueryRow(context.Background(),
				`SELECT "codeHash" FROM "RecoveryCode" WHERE "userId" = $1 LIMIT 1`, id).Scan(&hash)
			require.NoError(t, err)
			assert.NotEqual(t, auth.NormalizeRecoveryCode(code), hash)
			assert.Contains(t, hash, "$2") // bcrypt prefix
			break
		}
	})

	t.Run("invalid code keeps 2FA pending", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, _, codes := setupPending(t, e)

		result := e.ConfirmTotp(context.Background(), id, "000000", codes)
		assert.False(t, result.OK)
		assert.Equal(t, "Invalid authentication code", result.Message)

		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "PENDING", status)
	})

	t.Run("rejects when no pending enrollment", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)

		result := e.ConfirmTotp(context.Background(), id, "123456", []string{"AAAA-BBBB-CCCC"})
		assert.False(t, result.OK)
		assert.Equal(t, "No pending two-factor authentication setup", result.Message)
	})
}

func TestDisableTotp(t *testing.T) {
	t.Parallel()

	enableTotp := func(t *testing.T, e *env) (string, string) {
		t.Helper()
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)
		confirm := e.ConfirmTotp(context.Background(), id,
			validTotpCode(t, setup.Data.Secret, e.now), setup.Data.RecoveryCodes)
		require.True(t, confirm.OK, "confirm = %+v", confirm)
		return id, setup.Data.Secret
	}

	t.Run("valid code disables 2FA and deletes recovery codes", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret := enableTotp(t, e)

		result := e.DisableTotp(context.Background(), id, validTotpCode(t, secret, e.now))
		require.True(t, result.OK, "result = %+v", result)

		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "DISABLED", status)
		secretValue := e.column(t, `SELECT "totpSecret" FROM "User" WHERE id = $1`, id)
		assert.Nil(t, secretValue)

		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 0, codeCount)
	})

	t.Run("invalid code keeps 2FA enabled", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, _ := enableTotp(t, e)

		result := e.DisableTotp(context.Background(), id, "000000")
		assert.False(t, result.OK)

		status := e.column(t, `SELECT "totpStatus" FROM "User" WHERE id = $1`, id)
		assert.Equal(t, "ENABLED", status)
	})
}

func TestRegenerateRecoveryCodes(t *testing.T) {
	t.Parallel()

	t.Run("valid code replaces all codes", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)
		secret := setup.Data.Secret
		confirm := e.ConfirmTotp(context.Background(), id,
			validTotpCode(t, secret, e.now), setup.Data.RecoveryCodes)
		require.True(t, confirm.OK)

		result := e.RegenerateRecoveryCodes(context.Background(), id, validTotpCode(t, secret, e.now))
		require.True(t, result.OK, "result = %+v", result)
		assert.Len(t, result.Data.RecoveryCodes, 10)

		// Old codes must no longer work.
		oldNormalized := auth.NormalizeRecoveryCode(setup.Data.RecoveryCodes[0])
		var matchCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1 AND "codeHash" = $2`,
			id, oldNormalized).Scan(&matchCount)
		require.NoError(t, err)
		assert.Equal(t, 0, matchCount, "old plaintext must not be stored")
	})

	t.Run("invalid code changes nothing", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)
		confirm := e.ConfirmTotp(context.Background(), id,
			validTotpCode(t, setup.Data.Secret, e.now), setup.Data.RecoveryCodes)
		require.True(t, confirm.OK)

		result := e.RegenerateRecoveryCodes(context.Background(), id, "000000")
		assert.False(t, result.OK)

		var codeCount int
		err := e.db.Writer().QueryRow(context.Background(),
			`SELECT COUNT(*) FROM "RecoveryCode" WHERE "userId" = $1`, id).Scan(&codeCount)
		require.NoError(t, err)
		assert.Equal(t, 10, codeCount, "codes must be untouched")
	})
}

func TestLoginWithTotp(t *testing.T) {
	t.Parallel()

	enableTotp := func(t *testing.T, e *env, email string) (string, string, []string) {
		t.Helper()
		id := e.addUser(t, email, password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)
		confirm := e.ConfirmTotp(context.Background(), id,
			validTotpCode(t, setup.Data.Secret, e.now), setup.Data.RecoveryCodes)
		require.True(t, confirm.OK)
		return id, setup.Data.Secret, setup.Data.RecoveryCodes
	}

	t.Run("enabled without code returns totp-required", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		enableTotp(t, e, "totp@example.com")

		_, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password,
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginTotpRequired, result)
	})

	t.Run("enabled with valid code succeeds", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, secret, _ := enableTotp(t, e, "totp@example.com")

		identity, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password,
			TotpCode: validTotpCode(t, secret, e.now),
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginSuccess, result)
		assert.Equal(t, id, identity.UserID)
	})

	t.Run("enabled with wrong code is refused", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		enableTotp(t, e, "totp@example.com")

		_, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password, TotpCode: "000000",
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginRefused, result)
	})

	t.Run("enabled with valid recovery code succeeds and consumes it", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id, _, codes := enableTotp(t, e, "totp@example.com")

		identity, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password, TotpCode: codes[0],
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginSuccess, result)
		assert.Equal(t, id, identity.UserID)

		var used bool
		err = e.db.Writer().QueryRow(context.Background(),
			`SELECT used FROM "RecoveryCode" WHERE "userId" = $1 LIMIT 1`, id).Scan(&used)
		require.NoError(t, err)

		// The same recovery code must not work twice.
		_, result, err = e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password, TotpCode: codes[0],
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginRefused, result, "used recovery code must be refused")
	})

	t.Run("pending status does not require a second factor", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		id := e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)
		setup := e.SetupTotp(context.Background(), id)
		require.True(t, setup.OK)

		_, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password,
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginSuccess, result, "pending must not block login")
	})

	t.Run("disabled status login is unchanged", func(t *testing.T) {
		t.Parallel()
		e := newEnv(t, false)
		e.addUser(t, "totp@example.com", password, "TENANT", "CREDENTIALS", false)

		_, result, err := e.Login(context.Background(), usecase.LoginInput{
			Email: "totp@example.com", Password: password,
		})
		require.NoError(t, err)
		assert.Equal(t, usecase.LoginSuccess, result)
	})
}
