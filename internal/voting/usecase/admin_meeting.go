package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// AddMeetingBallot stores the vote an apartment cast at a meeting, entered
// into a draft.
func (s *Service) AddMeetingBallot(ctx context.Context, votingID, apartmentID string, rawAnswers voting.Answers, now time.Time) sharedusecase.Result[voting.IDResult] {
	if apartmentID == "" {
		return invalid[voting.IDResult](msgUnknownApartment)
	}
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.IDResult]()
	}
	if !voting.IsEditable(found.Source.Status) {
		return invalid[voting.IDResult](msgNotDraft)
	}
	parsed := voting.ValidateAnswers(rawAnswers, questionIDs(&found.Source), voting.AcceptedChoices(found.Source.AllowAbstain))
	if parsed.Failed {
		return invalid[voting.IDResult](parsed.Message)
	}
	id, outcome, err := s.Votings.AddMeetingBallot(ctx, votingID, found.Source.Hoa.ID, apartmentID, parsed.Value, found.UpdatedAt, now)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	switch outcome {
	case votingstore.MeetingAdded:
		s.recordMeetingBallot(ctx, telemetry.MeetingBallotAdded)
		return sharedusecase.Ok(voting.IDResult{ID: id})
	case votingstore.MeetingUnknownApartment:
		return invalid[voting.IDResult](msgUnknownApartment)
	case votingstore.MeetingDuplicate:
		return invalid[voting.IDResult](msgDuplicateMeeting)
	default:
		return invalid[voting.IDResult](msgChangedAgain)
	}
}

// RemoveMeetingBallot removes a meeting ballot of a draft. The id may be the
// ballot's or its apartment's.
func (s *Service) RemoveMeetingBallot(ctx context.Context, votingID, ballotOrApartmentID string) sharedusecase.Result[voting.IDResult] {
	removed, err := s.Votings.DeleteMeetingBallot(ctx, votingID, ballotOrApartmentID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if !removed {
		return sharedusecase.NotFound[voting.IDResult](msgNoMeetingBallot)
	}
	s.recordMeetingBallot(ctx, telemetry.MeetingBallotRemoved)
	return sharedusecase.Ok(voting.IDResult{ID: ballotOrApartmentID})
}
