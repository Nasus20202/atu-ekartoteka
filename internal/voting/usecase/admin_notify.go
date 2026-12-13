package usecase

import (
	"context"
	"slices"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dates"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// NotifyVoters emails the selected eligible users about an open voting;
// ids that are not eligible voters of the HOA are ignored.
func (s *Service) NotifyVoters(ctx context.Context, votingID string, userIDs []string, now time.Time) sharedusecase.Result[voting.NotifyResult] {
	if len(userIDs) == 0 || len(userIDs) > voting.MaxNotificationRecipients {
		return invalid[voting.NotifyResult](msgChooseRecipient)
	}
	found, err := s.Votings.FindVotingByID(ctx, votingID)
	if err != nil {
		return failed[voting.NotifyResult](ctx, s, err, msgFailed)
	}
	if found == nil {
		return notFound[voting.NotifyResult]()
	}
	if !voting.IsOpen(found.Source.Status, found.Source.EndsAt, now) {
		return invalid[voting.NotifyResult](msgOnlyActive)
	}
	recipients, err := s.Votings.ListEligibleRecipients(ctx, found.Source.Hoa.ID, unique(userIDs))
	if err != nil {
		return failed[voting.NotifyResult](ctx, s, err, msgFailed)
	}
	endsAt := ""
	if found.Source.EndsAt != nil {
		endsAt = dates.FormatDateTime(*found.Source.EndsAt)
	}
	sent := 0
	for _, recipient := range recipients {
		name := ""
		if recipient.Name != nil {
			name = *recipient.Name
		}
		result := s.Mail.SendVotingNotification(ctx, recipient.Email, votingID,
			found.Source.Title, found.Source.Hoa.Name, endsAt, name)
		if result.OK {
			sent++
		}
	}
	return sharedusecase.Ok(voting.NotifyResult{Sent: sent, Failed: len(recipients) - sent})
}

func unique(ids []string) []string {
	out := slices.Clone(ids)
	slices.Sort(out)
	return slices.Compact(out)
}
