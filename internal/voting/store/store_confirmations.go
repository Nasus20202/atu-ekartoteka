package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// Confirmation is a pending ballot behind an emailed link.
type Confirmation struct {
	ID        string
	VotingID  string
	UserID    string
	Answers   voting.BallotAnswers
	ExpiresAt time.Time
}

// FindRecentConfirmation returns when the user's newest link was issued
// inside the window, or nil when there is none.
func (s *Votings) FindRecentConfirmation(ctx context.Context, userID string, since time.Time) (*time.Time, error) {
	createdAt, err := New(s.db.Writer()).FindRecentConfirmation(ctx, FindRecentConfirmationParams{
		UserID: userID, Since: ms(since),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &createdAt, nil
}

// SaveConfirmation stores a pending ballot, replacing the user's previous
// one for the voting.
func (s *Votings) SaveConfirmation(ctx context.Context, votingID, userID, tokenHash string,
	answers voting.BallotAnswers, expiresAt time.Time) (string, error) {
	raw, err := json.Marshal(answers)
	if err != nil {
		return "", err
	}
	id := cuid.New()
	err = s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		if err := q.DeleteConfirmationsForVotingUser(ctx, DeleteConfirmationsForVotingUserParams{
			VotingID: votingID, UserID: userID,
		}); err != nil {
			return err
		}
		inserted, err := q.InsertConfirmation(ctx, InsertConfirmationParams{
			ID: id, VotingID: votingID, UserID: userID, TokenHash: tokenHash,
			Answers: raw, ExpiresAt: ms(expiresAt),
		})
		id = inserted
		return err
	})
	return id, err
}

// FindConfirmationByTokenHash returns the pending ballot behind a link, or
// nil. Answers is nil when the stored JSON cannot be read.
func (s *Votings) FindConfirmationByTokenHash(ctx context.Context, tokenHash string) (*Confirmation, error) {
	row, err := New(s.db.Writer()).FindConfirmationByTokenHash(ctx, tokenHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	confirmation := &Confirmation{
		ID: row.ID, VotingID: row.VotingId, UserID: row.UserId, ExpiresAt: row.ExpiresAt,
	}
	var answers voting.BallotAnswers
	if json.Unmarshal(row.Answers, &answers) == nil {
		confirmation.Answers = answers
	}
	return confirmation, nil
}

// DeleteConfirmation removes a pending ballot.
func (s *Votings) DeleteConfirmation(ctx context.Context, id string) error {
	_, err := New(s.db.Writer()).DeleteConfirmationByID(ctx, id)
	return err
}
