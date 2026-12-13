package email

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// SendVerification sends the address confirmation e-mail.
func (s *Service) SendVerification(ctx context.Context, to, token, name string) Result {
	logging.FromContext(ctx, s.logger).Info("Sending verification email", zap.Int("tokenLength", len(token)), zap.Any("tokenFingerprint", tokenFingerprint(token)), zap.Bool("hasName", name != ""))
	return s.deliverContent(ctx, TypeVerification, to, func() (Content, error) {
		return VerificationMessage(token, name)
	})
}

// SendPasswordReset sends the password reset e-mail.
func (s *Service) SendPasswordReset(ctx context.Context, to, token, name string) Result {
	return s.deliverContent(ctx, TypePasswordReset, to, func() (Content, error) {
		return PasswordResetMessage(token, name)
	})
}

// SendAccountApproved sends the approval notification.
func (s *Service) SendAccountApproved(ctx context.Context, to, name string) Result {
	return s.deliverContent(ctx, TypeAccountApproved, to, func() (Content, error) {
		return AccountApprovedMessage(name)
	})
}

// SendAccountActivation sends the temporary password e-mail.
func (s *Service) SendAccountActivation(ctx context.Context, to, tempPassword, name string) Result {
	return s.deliverContent(ctx, TypeAccountActivation, to, func() (Content, error) {
		return AccountActivationMessage(to, tempPassword, name)
	})
}

// SendNewUserNotificationToAdmin tells an admin about a new registration.
func (s *Service) SendNewUserNotificationToAdmin(ctx context.Context, adminEmail, userEmail, userName, registrationDate string) Result {
	return s.deliverContent(ctx, TypeAdminNotification, adminEmail, func() (Content, error) {
		return NewUserAdminMessage(userEmail, userName, registrationDate)
	})
}

// SendVoteConfirmation sends the vote confirmation link.
func (s *Service) SendVoteConfirmation(ctx context.Context, to, token, votingTitle string, ballots []BallotSummary, validForMinutes int, name string) Result {
	return s.deliverContent(ctx, TypeVoteConfirmation, to, func() (Content, error) {
		return VoteConfirmationMessage(token, votingTitle, ballots, validForMinutes, name)
	})
}

// SendVotingNotification invites a tenant to a voting.
func (s *Service) SendVotingNotification(ctx context.Context, to, votingID, votingTitle, hoaName, endsAt, name string) Result {
	return s.deliverContent(ctx, TypeVotingNotification, to, func() (Content, error) {
		return VotingNotificationMessage(votingID, votingTitle, hoaName, endsAt, name)
	})
}
