package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
)

// TotpFields are the 2FA fields of an account.
type TotpFields struct {
	Status users.TotpStatus
	Secret *string
}

// FindTotpFields returns the 2FA status and encrypted secret of an account.
func (s *Users) FindTotpFields(ctx context.Context, id string) (*TotpFields, error) {
	row, err := New(s.db.Writer()).FindUserTotpFields(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &TotpFields{
		Status: users.TotpStatus(row.TotpStatus),
		Secret: row.TotpSecret,
	}, nil
}

// SetTotpPending stores an encrypted secret and marks 2FA as pending.
func (s *Users) SetTotpPending(ctx context.Context, id, encryptedSecret string, now time.Time) (*users.User, error) {
	return one(New(s.db.Writer()).SetUserTotpPending(ctx, SetUserTotpPendingParams{
		ID: id, Secret: &encryptedSecret, Now: now,
	}))
}

// StoredRecoveryCode is a stored recovery code with its bcrypt hash.
type StoredRecoveryCode struct {
	ID       string
	CodeHash string
}

// FindUnusedRecoveryCodes returns the unused recovery codes of an account.
func (s *Users) FindUnusedRecoveryCodes(ctx context.Context, userID string) ([]StoredRecoveryCode, error) {
	rows, err := New(s.db.Writer()).FindUnusedRecoveryCodesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	codes := make([]StoredRecoveryCode, len(rows))
	for i, row := range rows {
		codes[i] = StoredRecoveryCode{ID: row.ID, CodeHash: row.CodeHash}
	}
	return codes, nil
}

// MarkRecoveryCodeUsed consumes a recovery code.
func (s *Users) MarkRecoveryCodeUsed(ctx context.Context, id string, now time.Time) (bool, error) {
	rows, err := New(s.db.Writer()).MarkRecoveryCodeUsed(ctx, MarkRecoveryCodeUsedParams{
		ID: id, Now: now,
	})
	return rows > 0, err
}

// ConfirmTotpWithCodes promotes a pending enrollment to enabled and stores
// the recovery code hashes in one transaction, so a failure partway through
// leaves the account untouched.
func (s *Users) ConfirmTotpWithCodes(ctx context.Context, id string, codeHashes []string, now time.Time) (*users.User, error) {
	var updated *users.User
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		user, err := one(queries.ConfirmUserTotp(ctx, ConfirmUserTotpParams{ID: id, Now: now}))
		if err != nil {
			return err
		}
		if user == nil {
			return pgx.ErrNoRows
		}
		for _, hash := range codeHashes {
			if _, err := queries.InsertRecoveryCode(ctx, InsertRecoveryCodeParams{
				ID: cuid.New(), UserID: id, CodeHash: hash, Now: now,
			}); err != nil {
				return err
			}
		}
		updated = user
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return updated, err
}

// DisableTotpWithCleanup clears the 2FA state and deletes all recovery codes
// in one transaction.
func (s *Users) DisableTotpWithCleanup(ctx context.Context, id string, now time.Time) (*users.User, error) {
	var updated *users.User
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		user, err := one(queries.DisableUserTotp(ctx, DisableUserTotpParams{ID: id, Now: now}))
		if err != nil {
			return err
		}
		if user == nil {
			return pgx.ErrNoRows
		}
		if _, err := queries.DeleteRecoveryCodesByUserID(ctx, id); err != nil {
			return err
		}
		updated = user
		return nil
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return updated, err
}

// ReplaceRecoveryCodes deletes all existing recovery codes and inserts the
// new hashes in one transaction, so a failure never leaves the account
// without any codes.
func (s *Users) ReplaceRecoveryCodes(ctx context.Context, userID string, codeHashes []string, now time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		if _, err := queries.DeleteRecoveryCodesByUserID(ctx, userID); err != nil {
			return err
		}
		for _, hash := range codeHashes {
			if _, err := queries.InsertRecoveryCode(ctx, InsertRecoveryCodeParams{
				ID: cuid.New(), UserID: userID, CodeHash: hash, Now: now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
