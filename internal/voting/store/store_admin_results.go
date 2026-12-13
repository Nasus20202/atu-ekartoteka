package store

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// ListVotingBallots lists who voted what, for the admin, grouped by ballot.
func (s *Votings) ListVotingBallots(ctx context.Context, votingID string) ([]voting.VoterSource, error) {
	rows, err := New(s.db.Reader(ctx)).ListVotingBallotVotes(ctx, votingID)
	if err != nil {
		return nil, err
	}
	ballots := []voting.VoterSource{}
	for _, row := range rows {
		if len(ballots) == 0 || ballots[len(ballots)-1].ID != row.BallotID {
			ballots = append(ballots, voterSourceOf(row))
		}
		last := &ballots[len(ballots)-1]
		last.Votes = append(last.Votes, voting.Vote{QuestionID: row.QuestionId, Choice: voting.Choice(row.Choice)})
	}
	return ballots, nil
}

func voterSourceOf(row ListVotingBallotVotesRow) voting.VoterSource {
	source := voting.VoterSource{
		ID: row.BallotID, CreatedAt: row.CreatedAt,
		Apartment: voting.VoterApartment{
			Owner: row.Owner, Address: row.Address, Building: row.Building,
			Number: row.Number, ShareRatio: row.ShareRatio,
		},
	}
	if row.BallotUserID != nil {
		email := ""
		if row.UserEmail != nil {
			email = *row.UserEmail
		}
		source.User = &voting.VoterAccount{Name: row.UserName, Email: email}
	}
	return source
}

// CountVoteChoices counts every choice per question in the database.
func (s *Votings) CountVoteChoices(ctx context.Context, votingID string) ([]voting.VoteCountRow, error) {
	rows, err := New(s.db.Reader(ctx)).CountVoteChoices(ctx, votingID)
	if err != nil {
		return nil, err
	}
	list := make([]voting.VoteCountRow, len(rows))
	for i, row := range rows {
		list[i] = voting.VoteCountRow{QuestionID: row.QuestionId, Choice: voting.Choice(row.Choice), Count: int(row.Count)}
	}
	return list, nil
}

// SumSharesByQuestionChoice sums the udziały per question and choice.
func (s *Votings) SumSharesByQuestionChoice(ctx context.Context, votingID string) ([]voting.ShareRow, float64, error) {
	rows, err := New(s.db.Reader(ctx)).SumSharesByQuestionChoice(ctx, votingID)
	if err != nil {
		return nil, 0, err
	}
	list := make([]voting.ShareRow, len(rows))
	for i, row := range rows {
		list[i] = voting.ShareRow{QuestionID: row.QuestionId, Choice: voting.Choice(row.Choice), Share: row.Share}
	}
	participating, err := New(s.db.Reader(ctx)).SumParticipatingShare(ctx, votingID)
	return list, participating, err
}

// SumHoaShares totals the udziały of the HOA's active apartments.
func (s *Votings) SumHoaShares(ctx context.Context, hoaID string) (HoaShares, error) {
	row, err := New(s.db.Reader(ctx)).SumHoaShares(ctx, hoaID)
	if err != nil {
		return HoaShares{}, err
	}
	return HoaShares(row), nil
}

// CountHoaApartments counts the active apartments of the HOA.
func (s *Votings) CountHoaApartments(ctx context.Context, hoaID string) (int, error) {
	count, err := New(s.db.Reader(ctx)).CountHoaApartments(ctx, hoaID)
	return int(count), err
}
