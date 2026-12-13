package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

func waitingLabel(apartment votingstore.VoterApartmentInfo) string {
	return labels.FormatApartment(apartment.Apartment)
}

// TenantVotings lists the votings of the given statuses visible to the user.
func (s *Service) TenantVotings(ctx context.Context, userID string, statuses []voting.Status, now time.Time) sharedusecase.Result[[]voting.TenantDto] {
	approved, err := s.approved(ctx, userID)
	if err != nil {
		return failed[[]voting.TenantDto](ctx, s, err, msgFailed)
	}
	if !approved {
		return forbidden[[]voting.TenantDto]()
	}
	sources, err := s.Votings.ListTenantVotings(ctx, userID, statuses)
	if err != nil {
		return failed[[]voting.TenantDto](ctx, s, err, msgFailed)
	}
	list := make([]voting.TenantDto, len(sources))
	for i, source := range sources {
		list[i] = voting.ToTenantDto(source, now)
	}
	return sharedusecase.Ok(list)
}

// DashboardVotings lists the active votings visible to the user.
func (s *Service) DashboardVotings(ctx context.Context, userID string, now time.Time) sharedusecase.Result[[]voting.TenantDto] {
	return s.TenantVotings(ctx, userID, []voting.Status{voting.StatusActive}, now)
}

// TenantDetail returns a voting as the tenant sees it: the voting, the own
// ballots and the apartments that still wait for a vote.
func (s *Service) TenantDetail(ctx context.Context, userID, votingID string, now time.Time) sharedusecase.Result[voting.TenantDetailDto] {
	approved, err := s.approved(ctx, userID)
	if err != nil {
		return failed[voting.TenantDetailDto](ctx, s, err, msgFailed)
	}
	if !approved {
		return forbidden[voting.TenantDetailDto]()
	}
	source, err := s.Votings.FindTenantVoting(ctx, userID, votingID)
	if err != nil {
		return failed[voting.TenantDetailDto](ctx, s, err, msgFailed)
	}
	if source == nil {
		return notFound[voting.TenantDetailDto]()
	}
	owned, err := s.Votings.CountOwnedApartments(ctx, userID, source.Hoa.ID)
	if err != nil {
		return failed[voting.TenantDetailDto](ctx, s, err, msgFailed)
	}
	waiting, err := s.Votings.ListVotableApartments(ctx, userID, source.Hoa.ID, votingID)
	if err != nil {
		return failed[voting.TenantDetailDto](ctx, s, err, msgFailed)
	}
	detail := voting.TenantDetailDto{
		Voting:              voting.ToDto(*source),
		Open:                voting.IsOpen(source.Status, source.EndsAt, now),
		OwnedApartmentCount: owned,
		WaitingApartments:   make([]voting.WaitingApartmentDto, len(waiting)),
		OwnBallots:          []voting.OwnBallotDto{},
	}
	for i, apartment := range waiting {
		detail.WaitingApartments[i] = voting.WaitingApartmentDto{
			ID: apartment.ID, Label: waitingLabel(apartment), Share: apartment.Share,
		}
	}
	// Results are for admins: a tenant sees only their own answers, and only
	// once some apartment has voted.
	if len(waiting) < owned {
		sources, err := s.Votings.ListOwnBallots(ctx, userID, votingID)
		if err != nil {
			return failed[voting.TenantDetailDto](ctx, s, err, msgFailed)
		}
		for _, ballot := range sources {
			detail.OwnBallots = append(detail.OwnBallots, voting.ToOwnBallotDto(ballot))
		}
	}
	return sharedusecase.Ok(detail)
}
