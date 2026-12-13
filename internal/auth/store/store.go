// Package store holds the SQL of email verification codes and password reset
// tokens. Codes and tokens are stored as SHA-256 hashes.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
)

// Tokens runs the verification and reset queries on the primary: every one
// of them is a write or decides whether a link is still valid.
type Tokens struct {
	db *database.DB
}

// NewTokens creates the token store.
func NewTokens(db *database.DB) *Tokens {
	return &Tokens{db: db}
}

// Verification is a stored email verification code.
type Verification struct {
	ID        string
	UserID    string
	ExpiresAt time.Time
	Verified  bool
	CreatedAt time.Time
}

// PasswordReset is a stored reset token with the sign-in method of its account.
type PasswordReset struct {
	ID         string
	UserID     string
	ExpiresAt  time.Time
	Used       bool
	AuthMethod *auth.Method
}

// CreateVerification stores the hash of a new code and returns it.
func (s *Tokens) CreateVerification(ctx context.Context, userID, hashedCode string, expiresAt, now time.Time) (Verification, error) {
	row, err := New(s.db.Writer()).InsertEmailVerification(ctx, InsertEmailVerificationParams{
		ID: cuid.New(), UserID: userID, Code: hashedCode, ExpiresAt: expiresAt, Now: now,
	})
	return toVerification(row), err
}

// FindVerificationByCode returns the code with this hash, or nil.
func (s *Tokens) FindVerificationByCode(ctx context.Context, hashedCode string) (*Verification, error) {
	return oneVerification(New(s.db.Writer()).FindVerificationByCode(ctx, hashedCode))
}

// FindRecentVerification returns the user's newest code created since then, or nil.
func (s *Tokens) FindRecentVerification(ctx context.Context, userID string, since time.Time) (*Verification, error) {
	return oneVerification(New(s.db.Writer()).FindRecentVerification(ctx, FindRecentVerificationParams{UserID: userID, Since: since}))
}

// VerifyEmail marks the code and the user atomically. It returns false when
// the code was already consumed by a concurrent request.
func (s *Tokens) VerifyEmail(ctx context.Context, userID, verificationID string, now time.Time) (bool, error) {
	consumed := false
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		count, err := queries.ConsumeVerification(ctx, ConsumeVerificationParams{ID: verificationID, Now: now})
		if err != nil || count == 0 {
			return err
		}
		consumed = true
		return queries.MarkEmailVerified(ctx, MarkEmailVerifiedParams{ID: userID, Now: now})
	})
	return consumed && err == nil, err
}

// DeleteVerification removes one code.
func (s *Tokens) DeleteVerification(ctx context.Context, id string) error {
	return New(s.db.Writer()).DeleteVerificationByID(ctx, id)
}

// DeleteOtherVerifications removes the user's codes except the one to keep.
func (s *Tokens) DeleteOtherVerifications(ctx context.Context, userID, keepID string) error {
	return New(s.db.Writer()).DeleteOtherVerificationsForUser(ctx, DeleteOtherVerificationsForUserParams{UserID: userID, KeepID: keepID})
}

// DeleteExpiredVerifications removes expired and used codes.
func (s *Tokens) DeleteExpiredVerifications(ctx context.Context, now time.Time) (int64, error) {
	return New(s.db.Writer()).DeleteExpiredVerifications(ctx, now)
}

// ReplacePasswordReset revokes the user's earlier tokens and stores the new
// one in one transaction, so a failure never leaves the user without a token.
func (s *Tokens) ReplacePasswordReset(ctx context.Context, userID, hashedToken string, expiresAt, now time.Time) error {
	return s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		if err := queries.DeletePasswordResetsForUser(ctx, userID); err != nil {
			return err
		}
		return queries.InsertPasswordReset(ctx, InsertPasswordResetParams{
			ID: cuid.New(), UserID: userID, Token: hashedToken, ExpiresAt: expiresAt, Now: now,
		})
	})
}

// FindPasswordReset returns the token with this hash, or nil.
func (s *Tokens) FindPasswordReset(ctx context.Context, hashedToken string) (*PasswordReset, error) {
	row, err := New(s.db.Writer()).FindPasswordResetByToken(ctx, hashedToken)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var method *auth.Method
	if row.AuthMethod != nil {
		m := auth.Method(*row.AuthMethod)
		method = &m
	}
	return &PasswordReset{ID: row.ID, UserID: row.UserId, ExpiresAt: row.ExpiresAt, Used: row.Used, AuthMethod: method}, nil
}

// ResetPassword consumes the token and replaces the password atomically. It
// returns false when the token was used or expired in the meantime, so a
// replay cannot overwrite a password set by the first request.
func (s *Tokens) ResetPassword(ctx context.Context, userID, passwordHash, resetID string, now time.Time) (bool, error) {
	consumed := false
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		queries := New(tx)
		count, err := queries.ConsumePasswordReset(ctx, ConsumePasswordResetParams{ID: resetID, Now: now})
		if err != nil || count == 0 {
			return err
		}
		consumed = true
		return queries.SetUserPassword(ctx, SetUserPasswordParams{ID: userID, Password: &passwordHash, Now: now})
	})
	return consumed && err == nil, err
}

// DeleteExpiredPasswordResets removes expired and used tokens.
func (s *Tokens) DeleteExpiredPasswordResets(ctx context.Context, now time.Time) (int64, error) {
	return New(s.db.Writer()).DeleteExpiredPasswordResets(ctx, now)
}

func oneVerification(row EmailVerification, err error) (*Verification, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	v := toVerification(row)
	return &v, nil
}

func toVerification(row EmailVerification) Verification {
	return Verification{ID: row.ID, UserID: row.UserId, ExpiresAt: row.ExpiresAt, Verified: row.Verified, CreatedAt: row.CreatedAt}
}
