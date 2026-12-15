package usecase

import (
	"context"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// AdminDetail returns a voting with its results, ballots, eligible voters
// and the apartments a meeting ballot can still be entered for.
func (s *Service) AdminDetail(ctx context.Context, votingID string) sharedusecase.Result[voting.AdminDetailDto] {
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.AdminDetailDto](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.AdminDetailDto]()
	}
	dto := voting.AdminDetailDto{Voting: voting.ToDto(found.Source)}
	if err := s.fillDetail(ctx, &dto, found); err != nil {
		return failed[voting.AdminDetailDto](ctx, s, err, msgFailed)
	}
	return sharedusecase.Ok(dto)
}

func (s *Service) fillDetail(ctx context.Context, dto *voting.AdminDetailDto, found *votingstore.AdminVoting) error {
	counts, err := s.Votings.CountVoteChoices(ctx, found.Source.ID)
	if err != nil {
		return err
	}
	shareRows, participating, err := s.Votings.SumSharesByQuestionChoice(ctx, found.Source.ID)
	if err != nil {
		return err
	}
	hoaShares, err := s.Votings.SumHoaShares(ctx, found.Source.Hoa.ID)
	if err != nil {
		return err
	}
	ballots, err := s.Votings.ListVotingBallots(ctx, found.Source.ID)
	if err != nil {
		return err
	}
	eligible, err := s.Votings.ListEligibleVoters(ctx, found.Source.Hoa.ID, found.Source.ID)
	if err != nil {
		return err
	}
	apartmentTotal, err := s.Votings.CountHoaApartments(ctx, found.Source.Hoa.ID)
	if err != nil {
		return err
	}
	meeting, err := s.Votings.ListMeetingApartments(ctx, found.Source.Hoa.ID, found.Source.ID, "")
	if err != nil {
		return err
	}
	dto.BallotCount = found.BallotCount
	dto.ApartmentTotal = apartmentTotal
	dto.TurnoutByApartmentsPercent = voting.ChoicePercent(found.BallotCount, apartmentTotal)
	dto.TurnoutBySharePercent = voting.SharePercent(participating, hoaShares.Total)
	dto.ParticipatingShare = participating
	dto.TotalShare = hoaShares.Total
	dto.WithoutShareCount = hoaShares.WithoutShare
	dto.SharesAddUp = voting.SharesAddUp(hoaShares.Total)
	decided := found.Source.Status != voting.StatusActive
	dto.Results = voting.ToQuestionResults(found.Source.Questions, counts, shareRows, hoaShares.Total, decided)
	dto.Ballots = make([]voting.VoterDto, len(ballots))
	for i, ballot := range ballots {
		dto.Ballots[i] = voting.ToVoterDto(ballot)
	}
	dto.EligibleVoters = make([]voting.EligibleVoterDto, len(eligible))
	for i, voter := range eligible {
		dto.EligibleVoters[i] = voting.ToEligibleVoterDto(voter)
	}
	dto.MeetingApartments = make([]voting.ApartmentOption, len(meeting))
	for i, apartment := range meeting {
		dto.MeetingApartments[i] = voting.ToMeetingApartmentDto(apartment)
	}
	return nil
}

// ListMeetingApartments lists the apartments an admin can still enter a
// meeting ballot for, narrowed by the search.
func (s *Service) ListMeetingApartments(ctx context.Context, votingID, search string) sharedusecase.Result[[]voting.ApartmentOption] {
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[[]voting.ApartmentOption](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[[]voting.ApartmentOption]()
	}
	apartments, err := s.Votings.ListMeetingApartments(ctx, found.Source.Hoa.ID, votingID, search)
	if err != nil {
		return failed[[]voting.ApartmentOption](ctx, s, err, msgFailed)
	}
	list := make([]voting.ApartmentOption, len(apartments))
	for i, apartment := range apartments {
		list[i] = voting.ToMeetingApartmentDto(apartment)
	}
	return sharedusecase.Ok(list)
}
