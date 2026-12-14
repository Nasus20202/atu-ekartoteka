package store

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/cuid"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

const uniqueViolation = "23505"

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}

// AddMeetingBallotResult is the outcome of entering a meeting ballot.
type AddMeetingBallotResult string

// Outcomes of entering a meeting ballot.
const (
	MeetingAdded            AddMeetingBallotResult = "added"
	MeetingChanged          AddMeetingBallotResult = "changed"
	MeetingUnknownApartment AddMeetingBallotResult = "unknown-apartment"
	MeetingDuplicate        AddMeetingBallotResult = "duplicate"
)

// AddMeetingBallot stores the vote an apartment cast at a meeting, in an
// unchanged draft; `readAt` is the draft's updatedAt when it was read.
func (s *Votings) AddMeetingBallot(ctx context.Context, votingID, hoaID, apartmentID string,
	answers voting.Answers, readAt, now time.Time) (string, AddMeetingBallotResult, error) {
	ballotID := cuid.New()
	var outcome AddMeetingBallotResult
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		touched, err := q.TouchVotingAt(ctx, TouchVotingAtParams{Now: ms(now), ID: votingID, ReadAt: ms(readAt)})
		if err != nil {
			return err
		}
		if touched == 0 {
			outcome = MeetingChanged
			return nil
		}
		if _, err := q.FindActiveHoaApartment(ctx, FindActiveHoaApartmentParams{ID: apartmentID, HoaID: hoaID}); errors.Is(err, pgx.ErrNoRows) {
			outcome = MeetingUnknownApartment
			return nil
		} else if err != nil {
			return err
		}
		outcome = MeetingAdded
		inserted, err := q.InsertBallot(ctx, InsertBallotParams{
			ID: ballotID, VotingID: votingID, ApartmentID: apartmentID, UserID: nil,
		})
		if err != nil {
			return err
		}
		ballotID = inserted
		return insertVotes(ctx, q, ballotID, answers)
	})
	if isUniqueViolation(err) {
		return "", MeetingDuplicate, nil
	}
	if outcome != MeetingAdded {
		return "", outcome, err
	}
	return ballotID, outcome, err
}

func insertVotes(ctx context.Context, q *Queries, ballotID string, answers voting.Answers) error {
	// Sorted by question id so concurrent inserts lock rows in one order.
	ids := make([]string, 0, len(answers))
	for id := range answers {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, questionID := range ids {
		if err := q.InsertBallotVote(ctx, InsertBallotVoteParams{
			ID: cuid.New(), BallotID: ballotID, QuestionID: questionID, Choice: VoteChoice(answers[questionID]),
		}); err != nil {
			return err
		}
	}
	return nil
}

// DeleteMeetingBallot removes a ballot entered by an admin, only while the
// voting is a draft. The id may be the ballot's or its apartment's; both
// deletes run in one transaction, so a second match cannot appear between
// them.
func (s *Votings) DeleteMeetingBallot(ctx context.Context, votingID, ballotOrApartmentID string) (bool, error) {
	removed := false
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		rows, err := q.DeleteMeetingBallotByID(ctx, DeleteMeetingBallotByIDParams{
			BallotID: ballotOrApartmentID, VotingID: votingID,
		})
		if err != nil || rows > 0 {
			removed = rows > 0
			return err
		}
		rows, err = q.DeleteMeetingBallotByApartment(ctx, DeleteMeetingBallotByApartmentParams{
			ApartmentID: ballotOrApartmentID, VotingID: votingID,
		})
		removed = rows > 0
		return err
	})
	return removed, err
}

// CastResult is the outcome of casting confirmed ballots.
type CastResult string

// Outcomes of casting ballots.
const (
	CastOK            CastResult = "ok"
	CastClosed        CastResult = "closed"
	CastConsumed      CastResult = "consumed"
	CastNothingToVote CastResult = "nothing-to-vote"
	CastDuplicate     CastResult = "duplicate"
)

// CastBallots consumes the confirmation and stores the ballot of each
// answered apartment that has not voted, in one transaction.
func (s *Votings) CastBallots(ctx context.Context, confirmationID, votingID, hoaID, userID string,
	answers voting.BallotAnswers, now time.Time) (int, CastResult, error) {
	count := 0
	outcome := CastOK
	err := s.db.InTx(ctx, func(ctx context.Context, tx database.Querier) error {
		q := New(tx)
		state, err := q.FindVotingOpenState(ctx, votingID)
		if errors.Is(err, pgx.ErrNoRows) {
			outcome = CastClosed
			return nil
		}
		if err != nil {
			return err
		}
		if !voting.IsOpen(voting.Status(state.Status), state.EndsAt, now) {
			outcome = CastClosed
			return nil
		}
		consumed, err := q.DeleteConfirmationByID(ctx, confirmationID)
		if err != nil {
			return err
		}
		if consumed == 0 {
			outcome = CastConsumed
			return nil
		}
		ids := make([]string, 0, len(answers))
		for id := range answers {
			ids = append(ids, id)
		}
		castable, err := q.ListCastableApartments(ctx, ListCastableApartmentsParams{
			ApartmentIds: ids, UserID: userID, HoaID: hoaID, VotingID: votingID,
		})
		if err != nil {
			return err
		}
		if len(castable) == 0 {
			outcome = CastNothingToVote
			return nil
		}
		slices.Sort(castable)
		for _, apartmentID := range castable {
			ballotID, err := q.InsertBallot(ctx, InsertBallotParams{
				ID: cuid.New(), VotingID: votingID, ApartmentID: apartmentID, UserID: &userID,
			})
			if err != nil {
				return err
			}
			if err := insertVotes(ctx, q, ballotID, answers[apartmentID]); err != nil {
				return err
			}
			count++
		}
		return nil
	})
	if isUniqueViolation(err) {
		return 0, CastDuplicate, nil
	}
	if err != nil {
		return 0, "", err
	}
	if outcome != CastOK {
		return 0, outcome, nil
	}
	return count, outcome, nil
}
