package usecase

import (
	"context"
	"time"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// UpdateVoting replaces a draft voting and its questions.
func (s *Service) UpdateVoting(ctx context.Context, votingID string, request voting.InputRequest, now time.Time) sharedusecase.Result[voting.IDResult] {
	parsed := voting.ValidateInput(request)
	if parsed.Failed {
		return invalid[voting.IDResult](parsed.Message)
	}
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.IDResult]()
	}
	if !voting.IsEditable(found.Source.Status) {
		return invalid[voting.IDResult](msgNotEditable)
	}
	exists, err := s.Votings.HoaExists(ctx, parsed.Value.HoaID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if !exists {
		return invalid[voting.IDResult](msgUnknownHOA)
	}
	outcome, err := s.Votings.UpdateDraftVoting(ctx, votingID, parsed.Value, now)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	switch outcome {
	case votingstore.UpdateUpdated:
		return sharedusecase.Ok(voting.IDResult{ID: votingID})
	case votingstore.UpdateLocked:
		return invalid[voting.IDResult](msgLocked)
	default:
		return invalid[voting.IDResult](msgConflict)
	}
}

// ChangeStatus moves a voting to the next status.
func (s *Service) ChangeStatus(ctx context.Context, votingID, status string, now time.Time) sharedusecase.Result[voting.StatusResult] {
	if !voting.IsStatus(status) {
		return invalid[voting.StatusResult](msgInvalidData)
	}
	to := voting.Status(status)
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.StatusResult](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.StatusResult]()
	}
	if !voting.CanTransition(found.Source.Status, to) {
		return invalid[voting.StatusResult](msgCannotChange)
	}
	if to == voting.StatusActive && found.Source.EndsAt != nil && !found.Source.EndsAt.After(now) {
		return invalid[voting.StatusResult](msgDeadlinePassed)
	}
	changed, err := s.Votings.ChangeVotingStatus(ctx, votingID, found.Source.Status, to, now)
	if err != nil {
		return failed[voting.StatusResult](ctx, s, err, msgFailed)
	}
	if !changed {
		return invalid[voting.StatusResult](msgConflict)
	}
	s.recordStatusChange(ctx, string(to))
	return sharedusecase.Ok(voting.StatusResult{Status: to})
}

// DeleteVoting deletes a draft voting.
func (s *Service) DeleteVoting(ctx context.Context, votingID string) sharedusecase.Result[voting.IDResult] {
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.IDResult]()
	}
	if !voting.IsEditable(found.Source.Status) {
		return invalid[voting.IDResult](msgNotEditable)
	}
	deleted, err := s.Votings.DeleteDraftVoting(ctx, votingID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if !deleted {
		return sharedusecase.Result[voting.IDResult]{Code: sharedusecase.CodeFailed, Message: msgConflict}
	}
	s.recordDeletion(ctx)
	return sharedusecase.Ok(voting.IDResult{ID: votingID})
}
