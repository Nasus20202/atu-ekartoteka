package usecase

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
)

// The record* helpers count voting metrics when a recorder is wired; a nil
// Metrics records nothing, so flows work unchanged without telemetry.

func (s *Service) recordStatusChange(ctx context.Context, status string) {
	if s.Metrics == nil {
		return
	}
	s.Metrics.RecordStatusChange(ctx, status)
}

func (s *Service) recordDeletion(ctx context.Context) {
	if s.Metrics == nil {
		return
	}
	s.Metrics.RecordDeletion(ctx)
}

func (s *Service) recordMeetingBallot(ctx context.Context, action telemetry.MeetingBallotAction) {
	if s.Metrics == nil {
		return
	}
	s.Metrics.RecordMeetingBallot(ctx, action)
}

func (s *Service) recordConfirmation(ctx context.Context, result telemetry.ConfirmationResult, reason telemetry.RejectionReason) {
	if s.Metrics == nil {
		return
	}
	s.Metrics.RecordConfirmation(ctx, result, reason)
}

// recordRejection counts a refused link with its metric reason.
func (s *Service) recordRejection(ctx context.Context, reason telemetry.RejectionReason) {
	s.recordConfirmation(ctx, telemetry.ConfirmationRejected, reason)
}

func (s *Service) recordBallots(ctx context.Context, count int) {
	if s.Metrics == nil {
		return
	}
	s.Metrics.RecordBallots(ctx, count)
}
