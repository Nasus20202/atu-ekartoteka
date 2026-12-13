package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func TestVotingStoreMethodsFailOnCancelledContext(t *testing.T) {
	db := dbtest.New(t).DB
	s := store.NewVotings(db)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	now := time.Now()

	checks := map[string]func() error{
		"FindVotingByID": func() error {
			_, err := s.FindVotingByID(ctx, "v1")
			return err
		},
		"ListAdminVotings": func() error {
			_, err := s.ListAdminVotings(ctx, voting.AllVotings)
			return err
		},
		"CountVotingsByStatus": func() error {
			_, err := s.CountVotingsByStatus(ctx)
			return err
		},
		"HoaExists": func() error {
			_, err := s.HoaExists(ctx, "h1")
			return err
		},
		"CreateVoting": func() error {
			_, err := s.CreateVoting(ctx, voting.Input{}, now)
			return err
		},
		"UpdateDraftVoting": func() error {
			_, err := s.UpdateDraftVoting(ctx, "v1", voting.Input{}, now)
			return err
		},
		"ChangeVotingStatus": func() error {
			_, err := s.ChangeVotingStatus(ctx, "v1", voting.StatusDraft, voting.StatusActive, now)
			return err
		},
		"DeleteDraftVoting": func() error {
			_, err := s.DeleteDraftVoting(ctx, "v1")
			return err
		},
		"ListVotingBallots": func() error {
			_, err := s.ListVotingBallots(ctx, "v1")
			return err
		},
		"CountVoteChoices": func() error {
			_, err := s.CountVoteChoices(ctx, "v1")
			return err
		},
		"SumSharesByQuestionChoice": func() error {
			_, _, err := s.SumSharesByQuestionChoice(ctx, "v1")
			return err
		},
		"SumHoaShares": func() error {
			_, err := s.SumHoaShares(ctx, "h1")
			return err
		},
		"CountHoaApartments": func() error {
			_, err := s.CountHoaApartments(ctx, "h1")
			return err
		},
		"ListEligibleVoters": func() error {
			_, err := s.ListEligibleVoters(ctx, "h1", "v1")
			return err
		},
		"ListEligibleRecipients": func() error {
			_, err := s.ListEligibleRecipients(ctx, "h1", nil)
			return err
		},
		"ListMeetingApartments": func() error {
			_, err := s.ListMeetingApartments(ctx, "h1", "v1", "")
			return err
		},
		"ListTenantVotings": func() error {
			_, err := s.ListTenantVotings(ctx, "u", nil)
			return err
		},
		"FindTenantVoting": func() error {
			_, err := s.FindTenantVoting(ctx, "u", "v1")
			return err
		},
		"CountOwnedApartments": func() error {
			_, err := s.CountOwnedApartments(ctx, "u", "h1")
			return err
		},
		"ListVotableApartments": func() error {
			_, err := s.ListVotableApartments(ctx, "u", "h1", "v1")
			return err
		},
		"ListOwnedApartmentsByIDs": func() error {
			_, err := s.ListOwnedApartmentsByIDs(ctx, "u", "h1", []string{"a1"})
			return err
		},
		"ListOwnBallots": func() error {
			_, err := s.ListOwnBallots(ctx, "u", "v1")
			return err
		},
		"CountAwaiting": func() error {
			_, err := s.CountAwaiting(ctx, "u", now)
			return err
		},
		"AddMeetingBallot": func() error {
			_, _, err := s.AddMeetingBallot(ctx, "v1", "h1", "a1", voting.Answers{}, now, now)
			return err
		},
		"DeleteMeetingBallot": func() error {
			_, err := s.DeleteMeetingBallot(ctx, "v1", "a1")
			return err
		},
	}
	for name, check := range checks {
		err := check()
		require.Error(t, err, "%s with cancelled context: want error", name)
	}
}
