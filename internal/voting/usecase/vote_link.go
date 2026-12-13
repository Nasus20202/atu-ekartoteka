package usecase

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// resolveLink reads an emailed link for its owner, at `now`. It writes
// nothing: confirming removes expired and unreadable links. A refused link is
// counted here, so opening the page and confirming count exactly once each.
func (s *Service) resolveLink(ctx context.Context, userID, token string, now time.Time) (*resolvedLink, sharedusecase.Result[voting.VoteLink]) {
	fail := func(reason telemetry.RejectionReason, result sharedusecase.Result[voting.VoteLink]) (*resolvedLink, sharedusecase.Result[voting.VoteLink]) {
		if reason != "" {
			s.recordRejection(ctx, reason)
		}
		return nil, result
	}
	if !voting.IsConfirmationTokenFormat(token) {
		return fail(telemetry.RejectionInvalidLink, invalid[voting.VoteLink](msgLinkInvalid))
	}
	pending, err := s.Votings.FindConfirmationByTokenHash(ctx, voting.HashConfirmationToken(token))
	if err != nil {
		return fail("", failed[voting.VoteLink](ctx, s, err, msgFailed))
	}
	if pending == nil {
		return fail(telemetry.RejectionInvalidLink, invalid[voting.VoteLink](msgLinkInvalid))
	}
	// A link opened by anyone but its owner looks the same as an unknown one.
	if pending.UserID != userID {
		return fail(telemetry.RejectionForeignLink, invalid[voting.VoteLink](msgLinkInvalid))
	}
	if pending.ExpiresAt.UnixMilli() <= now.UnixMilli() {
		if err := s.Votings.DeleteConfirmation(ctx, pending.ID); err != nil {
			s.logFailed(ctx, err)
		}
		return fail(telemetry.RejectionExpired, invalid[voting.VoteLink](msgLinkInvalid))
	}
	source, denial, failure := s.resolveOpenVotingDenial(ctx, userID, pending.VotingID, now)
	if failure.Code != "" {
		// Not-found and closed count as closed; no-access and failures do not.
		reason := telemetry.RejectionReason("")
		if denial == denialNotFound || denial == denialClosed {
			reason = telemetry.RejectionClosed
		}
		return fail(reason, sharedusecase.Failure[voting.VoteLink](failure))
	}
	answers, owned, ok := s.readableAnswers(ctx, userID, source, pending)
	if !ok {
		if err := s.Votings.DeleteConfirmation(ctx, pending.ID); err != nil {
			s.logFailed(ctx, err)
		}
		// Unreadable answers count as an invalid link.
		return fail(telemetry.RejectionInvalidLink, invalid[voting.VoteLink](msgLinkInvalid))
	}
	return &resolvedLink{confirmation: pending, source: source, answers: answers, owned: owned}, sharedusecase.Result[voting.VoteLink]{}
}

type resolvedLink struct {
	confirmation *votingstore.Confirmation
	source       *voting.Source
	answers      voting.BallotAnswers
	owned        []votingstore.VoterApartmentInfo
}

// readableAnswers keeps the stored answers of the apartments the user still
// owns and validates them against the voting.
func (s *Service) readableAnswers(ctx context.Context, userID string, source *voting.Source, pending *votingstore.Confirmation) (voting.BallotAnswers, []votingstore.VoterApartmentInfo, bool) {
	if pending.Answers == nil {
		return nil, nil, false
	}
	storedIDs := make([]string, 0, len(pending.Answers))
	for id := range pending.Answers {
		storedIDs = append(storedIDs, id)
	}
	owned, err := s.Votings.ListOwnedApartmentsByIDs(ctx, userID, source.Hoa.ID, storedIDs)
	if err != nil {
		s.logFailed(ctx, err)
		return nil, nil, false
	}
	filtered := voting.BallotAnswers{}
	kept := []votingstore.VoterApartmentInfo{}
	for _, apartment := range owned {
		if answers, voted := pending.Answers[apartment.ID]; voted {
			filtered[apartment.ID] = answers
			kept = append(kept, apartment)
		}
	}
	raw, err := json.Marshal(filtered)
	if err != nil {
		return nil, nil, false
	}
	ownedIDs := make([]string, len(kept))
	for i, apartment := range kept {
		ownedIDs[i] = apartment.ID
	}
	parsed := voting.ParseBallotAnswers(raw, ownedIDs, questionIDs(source), voting.AcceptedChoices(source.AllowAbstain))
	if parsed.Failed {
		return nil, nil, false
	}
	return parsed.Value, kept, true
}

// ResolveLink returns what the confirmation page shows for a link.
func (s *Service) ResolveLink(ctx context.Context, userID, token string, now time.Time) sharedusecase.Result[voting.VoteLink] {
	resolved, failure := s.resolveLink(ctx, userID, token, now)
	if failure.Code != "" {
		return failure
	}
	return sharedusecase.Ok(resolved.link())
}

func (r *resolvedLink) link() voting.VoteLink {
	ballots := []voting.LinkBallot{}
	for _, apartment := range r.owned {
		ballots = append(ballots, voting.LinkBallot{
			ApartmentID: apartment.ID,
			Apartment:   waitingLabel(apartment),
			Answers:     r.answers[apartment.ID],
		})
	}
	return voting.VoteLink{Voting: voting.ToDto(*r.source), Ballots: ballots}
}
