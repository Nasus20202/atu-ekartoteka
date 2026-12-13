package store

import (
	"context"
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// ListEligibleVoters lists approved users who own an active apartment of the
// HOA, grouped by user (rows ordered by user, then apartment).
func (s *Votings) ListEligibleVoters(ctx context.Context, hoaID, votingID string) ([]voting.EligibleVoterSource, error) {
	rows, err := New(s.db.Reader(ctx)).ListEligibleVoterApartments(ctx, ListEligibleVoterApartmentsParams{
		VotingID: votingID, HoaID: hoaID,
	})
	if err != nil {
		return nil, err
	}
	voters := []voting.EligibleVoterSource{}
	for _, row := range rows {
		if len(voters) == 0 || voters[len(voters)-1].ID != row.UserID {
			voters = append(voters, voting.EligibleVoterSource{
				ID: row.UserID, Name: row.UserName, Email: row.UserEmail,
			})
		}
		last := &voters[len(voters)-1]
		last.Apartments = append(last.Apartments, voting.EligibleApartment{
			OwnedApartment: voting.OwnedApartment{
				ID: row.ApartmentID, Owner: row.Owner,
				Apartment: apartmentOf(row.Address, row.Building, row.Number),
			},
			HasBallot: row.HasBallot,
		})
	}
	return voters, nil
}

// ListEligibleRecipients lists the ids among `userIDs` that are eligible
// voters of the HOA, with their address.
func (s *Votings) ListEligibleRecipients(ctx context.Context, hoaID string, userIDs []string) ([]Recipient, error) {
	rows, err := New(s.db.Writer()).ListEligibleRecipients(ctx, ListEligibleRecipientsParams{
		UserIds: userIDs, HoaID: hoaID,
	})
	if err != nil {
		return nil, err
	}
	list := make([]Recipient, len(rows))
	for i, row := range rows {
		list[i] = Recipient(row)
	}
	return list, nil
}

// ListMeetingApartments lists active apartments of the HOA without a ballot,
// narrowed by every word of the search.
func (s *Votings) ListMeetingApartments(ctx context.Context, hoaID, votingID, search string) ([]voting.OwnedApartment, error) {
	words := strings.FieldsFunc(search, func(r rune) bool { return r == ' ' || r == '/' || r == '\t' || r == '\n' })
	if words == nil {
		words = []string{}
	}
	rows, err := New(s.db.Reader(ctx)).ListMeetingApartments(ctx, ListMeetingApartmentsParams{
		HoaID: hoaID, VotingID: votingID, Words: words, RowLimit: voting.MaxApartmentOptions,
	})
	if err != nil {
		return nil, err
	}
	list := make([]voting.OwnedApartment, len(rows))
	for i, row := range rows {
		list[i] = voting.OwnedApartment{
			ID: row.ID, Owner: row.Owner, Apartment: apartmentOf(row.Address, row.Building, row.Number),
		}
	}
	return list, nil
}
