package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// ConfirmVote redeems the emailed link of the signed-in user and stores the
// ballots. Anything but a ticked declaration is refused before the link is
// touched, so the link stays usable.
func (s *Service) ConfirmVote(ctx context.Context, userID, token string, declared bool, now time.Time) sharedusecase.Result[voting.ConfirmResult] {
	if !declared {
		return invalid[voting.ConfirmResult](msgDeclaration)
	}
	resolved, failure := s.resolveLink(ctx, userID, token, now)
	if failure.Code != "" {
		return sharedusecase.Failure[voting.ConfirmResult](failure)
	}
	count, outcome, err := s.Votings.CastBallots(ctx, resolved.confirmation.ID,
		resolved.source.ID, resolved.source.Hoa.ID, userID, resolved.answers, now)
	if err != nil {
		return failed[voting.ConfirmResult](ctx, s, err, msgFailed)
	}
	switch outcome {
	case votingstore.CastOK:
		s.recordConfirmation(ctx, telemetry.ConfirmationConfirmed, "")
		s.recordBallots(ctx, count)
		return sharedusecase.Ok(voting.ConfirmResult{Ballots: count, VotingID: resolved.source.ID})
	case votingstore.CastClosed:
		s.recordRejection(ctx, telemetry.RejectionClosed)
		return invalid[voting.ConfirmResult](msgVotingEnded)
	case votingstore.CastConsumed:
		s.recordRejection(ctx, telemetry.RejectionInvalidLink)
		return invalid[voting.ConfirmResult](msgLinkInvalid)
	case votingstore.CastDuplicate:
		s.recordRejection(ctx, telemetry.RejectionAlreadyVoted)
		return sharedusecase.Result[voting.ConfirmResult]{Code: sharedusecase.CodeFailed, Message: msgAllVoted}
	default:
		// Nothing left to vote for counts as already voted.
		s.recordRejection(ctx, telemetry.RejectionAlreadyVoted)
		return invalid[voting.ConfirmResult](msgAllVoted)
	}
}
