package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// accessDenial is why a tenant may not vote in a voting.
type accessDenial string

// The denials of resolveOpenVotingDenial; "" is no denial (open or failed).
const (
	denialNoAccess accessDenial = "no-access"
	denialNotFound accessDenial = "not-found"
	denialClosed   accessDenial = "closed"
)

// resolveOpenVoting returns the voting a tenant may vote in at `now`.
func (s *Service) resolveOpenVoting(ctx context.Context, userID, votingID string, now time.Time) (*voting.Source, sharedusecase.Result[struct{}]) {
	source, _, failure := s.resolveOpenVotingDenial(ctx, userID, votingID, now)
	return source, failure
}

// resolveOpenVotingDenial is resolveOpenVoting with the denial kept, so a
// refused link can be counted with its rejection reason.
func (s *Service) resolveOpenVotingDenial(ctx context.Context, userID, votingID string, now time.Time) (*voting.Source, accessDenial, sharedusecase.Result[struct{}]) {
	approved, err := s.approved(ctx, userID)
	if err != nil {
		return nil, "", failed[struct{}](ctx, s, err, msgFailed)
	}
	if !approved {
		return nil, denialNoAccess, invalid[struct{}](msgNoAccess)
	}
	source, err := s.Votings.FindTenantVoting(ctx, userID, votingID)
	if err != nil {
		return nil, "", failed[struct{}](ctx, s, err, msgFailed)
	}
	if source == nil {
		return nil, denialNotFound, notFound[struct{}]()
	}
	if !voting.IsOpen(source.Status, source.EndsAt, now) {
		return nil, denialClosed, invalid[struct{}](msgVotingEnded)
	}
	return source, "", sharedusecase.Result[struct{}]{}
}

func questionIDs(source *voting.Source) []string {
	ids := make([]string, len(source.Questions))
	for i, question := range source.Questions {
		ids[i] = question.ID
	}
	return ids
}

// RequestConfirmation stores the answers and emails the one-time link that
// confirms them. The raw answers are the JSON of the ballot answers object.
func (s *Service) RequestConfirmation(ctx context.Context, userID, votingID string, rawAnswers json.RawMessage, now time.Time) sharedusecase.Result[voting.ConfirmationRequested] {
	source, failure := s.resolveOpenVoting(ctx, userID, votingID, now)
	if failure.Code != "" {
		return sharedusecase.Failure[voting.ConfirmationRequested](failure)
	}
	votable, err := s.Votings.ListVotableApartments(ctx, userID, source.Hoa.ID, votingID)
	if err != nil {
		return failed[voting.ConfirmationRequested](ctx, s, err, msgFailed)
	}
	if len(votable) == 0 {
		return invalid[voting.ConfirmationRequested](msgAllVoted)
	}
	votableIDs := make([]string, len(votable))
	ballotApartments := make([]voting.BallotApartment, len(votable))
	for i, apartment := range votable {
		votableIDs[i] = apartment.ID
		ballotApartments[i] = voting.BallotApartment{ID: apartment.ID, Apartment: apartment.Apartment}
	}
	parsed := voting.ParseBallotAnswers(rawAnswers, votableIDs, questionIDs(source), voting.AcceptedChoices(source.AllowAbstain))
	if parsed.Failed {
		return invalid[voting.ConfirmationRequested](parsed.Message)
	}
	recent, err := s.Votings.FindRecentConfirmation(ctx, userID, voting.RateLimitWindowStart(now))
	if err != nil {
		return failed[voting.ConfirmationRequested](ctx, s, err, msgFailed)
	}
	if recent != nil {
		if minutes := voting.MinutesUntilNextLink(*recent, now); minutes > 0 {
			s.recordConfirmation(ctx, telemetry.ConfirmationRateLimited, "")
			return invalid[voting.ConfirmationRequested](fmt.Sprintf("Wait %d min before resending the link", minutes))
		}
	}
	contact, err := s.Accounts.FindContact(ctx, userID)
	if err != nil {
		return failed[voting.ConfirmationRequested](ctx, s, err, msgFailed)
	}
	if contact == nil {
		return sharedusecase.Result[voting.ConfirmationRequested]{Code: sharedusecase.CodeFailed, Message: msgSendFailed}
	}
	token, err := voting.GenerateConfirmationToken()
	if err != nil {
		return failed[voting.ConfirmationRequested](ctx, s, err, msgSendFailed)
	}
	expiresAt := voting.ConfirmationExpiry(now)
	id, err := s.Votings.SaveConfirmation(ctx, votingID, userID, voting.HashConfirmationToken(token), parsed.Value, expiresAt)
	if err != nil {
		return failed[voting.ConfirmationRequested](ctx, s, err, msgFailed)
	}
	questions := make([]voting.QuestionText, len(source.Questions))
	for i, question := range source.Questions {
		questions[i] = voting.QuestionText{ID: question.ID, Text: question.Text}
	}
	summaries := voting.ToEmailBallots(ballotApartments, questions, parsed.Value)
	name := ""
	if contact.Name != nil {
		name = *contact.Name
	}
	result := s.Mail.SendVoteConfirmation(ctx, contact.Email, token, source.Title,
		toEmailBallots(summaries), voting.ConfirmationTTLMinutes, name)
	if !result.OK {
		if err := s.Votings.DeleteConfirmation(ctx, id); err != nil {
			s.logFailed(ctx, err)
		}
		s.recordConfirmation(ctx, telemetry.ConfirmationEmailFailed, "")
		return sharedusecase.Result[voting.ConfirmationRequested]{Code: sharedusecase.CodeFailed, Message: msgSendFailed}
	}
	s.recordConfirmation(ctx, telemetry.ConfirmationRequested, "")
	return sharedusecase.Ok(voting.ConfirmationRequested{ExpiresAt: isotime.Time(expiresAt)})
}

func toEmailBallots(summaries []voting.BallotSummary) []email.BallotSummary {
	list := make([]email.BallotSummary, len(summaries))
	for i, summary := range summaries {
		answers := make([]email.Answer, len(summary.Answers))
		for j, answer := range summary.Answers {
			answers[j] = email.Answer{Question: answer.Question, Answer: answer.Answer}
		}
		list[i] = email.BallotSummary{Apartment: summary.Apartment, Answers: answers}
	}
	return list
}
