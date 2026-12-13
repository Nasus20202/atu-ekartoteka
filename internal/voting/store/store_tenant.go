package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// VoterApartmentInfo is an apartment that may vote, with its label parts.
type VoterApartmentInfo struct {
	ID        string
	Apartment labels.Apartment
	Share     *float64
}

// ListTenantVotings lists the votings of the given statuses in HOAs where the
// user owns an active apartment, newest first.
func (s *Votings) ListTenantVotings(ctx context.Context, userID string, statuses []voting.Status) ([]voting.TenantSource, error) {
	rows, err := New(s.db.Reader(ctx)).ListTenantVotings(ctx, ListTenantVotingsParams{
		UserID: userID, Statuses: statusTexts(statuses),
	})
	if err != nil {
		return nil, err
	}
	list := make([]voting.TenantSource, len(rows))
	for i, row := range rows {
		list[i] = voting.TenantSource{
			ID: row.ID, Title: row.Title, Status: voting.Status(row.Status), EndsAt: row.EndsAt,
			HoaName: row.HoaName, ApartmentCount: int(row.ApartmentCount),
			QuestionCount: int(row.QuestionCount), BallotCount: int(row.BallotCount),
		}
	}
	return list, nil
}

// FindTenantVoting returns one visible voting of the user, or nil.
func (s *Votings) FindTenantVoting(ctx context.Context, userID, votingID string) (*voting.Source, error) {
	row, err := New(s.db.Writer()).FindTenantVoting(ctx, FindTenantVotingParams{
		ID: votingID, Statuses: statusTexts(voting.TenantVisibleStatuses), UserID: userID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	questions, err := s.listQuestions(ctx, New(s.db.Writer()), votingID)
	if err != nil {
		return nil, err
	}
	return &voting.Source{
		ID: row.ID, Title: row.Title, Description: row.Description, Status: voting.Status(row.Status),
		EndsAt: row.EndsAt, AllowAbstain: row.AllowAbstain,
		Hoa: voting.HoaRef{ID: row.HoaId, Name: row.HoaName}, Questions: questions,
	}, nil
}

func (s *Votings) listQuestions(ctx context.Context, q *Queries, votingID string) ([]voting.QuestionDto, error) {
	rows, err := q.ListVotingQuestions(ctx, votingID)
	if err != nil {
		return nil, err
	}
	return questionsOf(rows), nil
}

// ListQuestions lists the questions of a voting in order.
func (s *Votings) ListQuestions(ctx context.Context, votingID string) ([]voting.QuestionDto, error) {
	return s.listQuestions(ctx, New(s.db.Reader(ctx)), votingID)
}

// CountOwnedApartments counts the user's active apartments in the HOA.
func (s *Votings) CountOwnedApartments(ctx context.Context, userID, hoaID string) (int, error) {
	count, err := New(s.db.Writer()).CountOwnedApartments(ctx, CountOwnedApartmentsParams{
		UserID: userID, HoaID: hoaID,
	})
	return int(count), err
}

func voterApartments(rows []ListVotableApartmentsRow) []VoterApartmentInfo {
	list := make([]VoterApartmentInfo, len(rows))
	for i, row := range rows {
		list[i] = voterApartmentInfo(row.ID, row.Address, row.Building, row.Number, row.ShareRatio)
	}
	return list
}

// ListVotableApartments lists the user's active apartments in the HOA that
// have no ballot in the voting yet.
func (s *Votings) ListVotableApartments(ctx context.Context, userID, hoaID, votingID string) ([]VoterApartmentInfo, error) {
	rows, err := New(s.db.Writer()).ListVotableApartments(ctx, ListVotableApartmentsParams{
		UserID: userID, HoaID: hoaID, VotingID: votingID,
	})
	if err != nil {
		return nil, err
	}
	return voterApartments(rows), nil
}

// ListOwnedApartmentsByIDs lists the user's active apartments in the HOA
// among the given ids.
func (s *Votings) ListOwnedApartmentsByIDs(ctx context.Context, userID, hoaID string, ids []string) ([]VoterApartmentInfo, error) {
	rows, err := New(s.db.Writer()).ListOwnedApartmentsByIDs(ctx, ListOwnedApartmentsByIDsParams{
		UserID: userID, HoaID: hoaID, ApartmentIds: ids,
	})
	if err != nil {
		return nil, err
	}
	list := make([]VoterApartmentInfo, len(rows))
	for i, row := range rows {
		list[i] = voterApartmentInfo(row.ID, row.Address, row.Building, row.Number, row.ShareRatio)
	}
	return list, nil
}

// ListOwnBallots lists the ballots cast for the user's apartments: their own
// online ballots and those entered by an admin after a meeting.
func (s *Votings) ListOwnBallots(ctx context.Context, userID, votingID string) ([]voting.OwnBallotSource, error) {
	rows, err := New(s.db.Writer()).ListOwnBallotVotes(ctx, ListOwnBallotVotesParams{
		VotingID: votingID, UserID: userID,
	})
	if err != nil {
		return nil, err
	}
	ballots := []voting.OwnBallotSource{}
	for _, row := range rows {
		if len(ballots) == 0 || ballots[len(ballots)-1].ID != row.BallotID {
			ballots = append(ballots, voting.OwnBallotSource{
				ID: row.BallotID, UserID: row.BallotUserID,
				Apartment:  apartmentOf(row.Address, row.Building, row.Number),
				ShareRatio: row.ShareRatio,
			})
		}
		last := &ballots[len(ballots)-1]
		last.Votes = append(last.Votes, voting.Vote{QuestionID: row.QuestionId, Choice: voting.Choice(row.Choice)})
	}
	return ballots, nil
}
