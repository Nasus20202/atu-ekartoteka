package store

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// CreateVoting inserts a draft voting with its questions.
func (s *Votings) CreateVoting(ctx context.Context, input voting.Input, now time.Time) (string, error) {
	id := cuid.New()
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		if _, err := q.CreateVoting(ctx, CreateVotingParams{
			ID: id, HoaID: input.HoaID, Title: input.Title, Description: input.Description,
			EndsAt: input.EndsAt, AllowAbstain: input.AllowAbstain, Now: ms(now),
		}); err != nil {
			return err
		}
		return insertQuestions(ctx, q, id, input.Questions)
	})
	return id, err
}

func insertQuestions(ctx context.Context, q *Queries, votingID string, questions []voting.QuestionInput) error {
	for position, question := range questions {
		if err := q.InsertVotingQuestion(ctx, InsertVotingQuestionParams{
			ID: cuid.New(), VotingID: votingID, Position: int32(position), Text: question.Text,
		}); err != nil {
			return err
		}
	}
	return nil
}

// UpdateDraftOutcome is the result of updating a draft.
type UpdateDraftOutcome string

// Outcomes of a draft update.
const (
	UpdateUpdated  UpdateDraftOutcome = "updated"
	UpdateNotDraft UpdateDraftOutcome = "not-draft"
	UpdateLocked   UpdateDraftOutcome = "locked"
)

// UpdateDraftVoting replaces a draft and its questions. With ballots entered,
// the HOA, the questions and the accepted answers are locked.
func (s *Votings) UpdateDraftVoting(ctx context.Context, id string, input voting.Input, now time.Time) (UpdateDraftOutcome, error) {
	outcome := UpdateUpdated
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		touched, err := q.TouchDraftVoting(ctx, TouchDraftVotingParams{Now: ms(now), ID: id})
		if err != nil {
			return err
		}
		if touched == 0 {
			outcome = UpdateNotDraft
			return nil
		}
		current, err := q.FindVotingByID(ctx, id)
		if err != nil {
			return err
		}
		locked := voting.LockedContent{HoaID: current.HoaId, AllowAbstain: current.AllowAbstain}
		questionRows, err := q.ListVotingQuestions(ctx, id)
		if err != nil {
			return err
		}
		for _, row := range questionRows {
			locked.Questions = append(locked.Questions, voting.QuestionInput{Text: row.Text})
		}
		hasBallots := current.BallotCount > 0
		if hasBallots && voting.ChangesBallotContent(locked, input) {
			outcome = UpdateLocked
			return nil
		}
		if _, err := q.UpdateDraftVoting(ctx, UpdateDraftVotingParams{
			HoaID: input.HoaID, Title: input.Title, Description: input.Description,
			EndsAt: input.EndsAt, AllowAbstain: input.AllowAbstain, Now: ms(now), ID: id,
		}); err != nil {
			return err
		}
		if hasBallots {
			return nil
		}
		if err := q.DeleteVotingQuestions(ctx, id); err != nil {
			return err
		}
		return insertQuestions(ctx, q, id, input.Questions)
	})
	return outcome, err
}

// ChangeVotingStatus moves the status only when it is still `from`.
func (s *Votings) ChangeVotingStatus(ctx context.Context, id string, from, to voting.Status, now time.Time) (bool, error) {
	rows, err := New(s.db.Writer()).ChangeVotingStatus(ctx, ChangeVotingStatusParams{
		ID: id, FromStatus: VotingStatus(from), ToStatus: VotingStatus(to), Now: ms(now),
	})
	return rows > 0, err
}

// DeleteDraftVoting deletes a voting only while it is a draft.
func (s *Votings) DeleteDraftVoting(ctx context.Context, id string) (bool, error) {
	rows, err := New(s.db.Writer()).DeleteDraftVoting(ctx, id)
	return rows > 0, err
}
