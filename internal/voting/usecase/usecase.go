// Package usecase holds the voting flows.
package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
)

// CodeForbidden is the result code for an account that may not read tenant
// votings; the HTTP layer answers 403 with it.
const CodeForbidden sharedusecase.Code = "forbidden"

// Messages of the results (English; the SPA translates them).
const (
	msgForbidden        = "Forbidden"
	msgNotFound         = "Voting not found"
	msgFailed           = "Failed to load the data"
	msgNoAccess         = "Your account has no access to votings"
	msgVotingEnded      = "The voting has ended"
	msgAllVoted         = "You have already voted for all your apartments"
	msgLinkInvalid      = "The link is invalid, expired or already used. Request a new one"
	msgDeclaration      = "Tick the declaration of the right to vote to cast your vote"
	msgSendFailed       = "Could not send the link. Try again later"
	msgNotEditable      = "Only a draft can be edited or deleted"
	msgUnknownHOA       = "HOA not found"
	msgConflict         = "The voting was changed in the meantime"
	msgDeadlinePassed   = "The voting deadline has already passed"
	msgInvalidData      = "Invalid data"
	msgCannotChange     = "The voting status cannot be changed this way"
	msgLocked           = "This voting has meeting ballots. Remove them to change the HOA, questions or abstain blocking"
	msgChooseRecipient  = "Choose notification recipients"
	msgOnlyActive       = "You can notify only about an active voting"
	msgNotDraft         = "Meeting ballots can be changed only in a draft"
	msgNoMeetingBallot  = "Meeting ballot not found in a draft"
	msgChangedAgain     = "The voting was changed in the meantime. Try again"
	msgUnknownApartment = "Choose an active apartment of this HOA"
	msgDuplicateMeeting = "A ballot has already been cast for this apartment"
)

const moduleVoting = "voting"

// Votings is the voting store.
type Votings interface {
	CountAwaiting(ctx context.Context, userID string, now time.Time) (int, error)
	ListTenantVotings(ctx context.Context, userID string, statuses []voting.Status) ([]voting.TenantSource, error)
	FindTenantVoting(ctx context.Context, userID, votingID string) (*voting.Source, error)
	CountOwnedApartments(ctx context.Context, userID, hoaID string) (int, error)
	ListVotableApartments(ctx context.Context, userID, hoaID, votingID string) ([]votingstore.VoterApartmentInfo, error)
	ListOwnedApartmentsByIDs(ctx context.Context, userID, hoaID string, ids []string) ([]votingstore.VoterApartmentInfo, error)
	ListOwnBallots(ctx context.Context, userID, votingID string) ([]voting.OwnBallotSource, error)
	FindVotingByID(ctx context.Context, id string) (*votingstore.AdminVoting, error)
	ListAdminVotings(ctx context.Context, query voting.ListQuery) ([]voting.ListItemSource, error)
	CountVotingsByStatus(ctx context.Context) (voting.StatusCountsDto, error)
	HoaExists(ctx context.Context, id string) (bool, error)
	CreateVoting(ctx context.Context, input voting.Input, now time.Time) (string, error)
	UpdateDraftVoting(ctx context.Context, id string, input voting.Input, now time.Time) (votingstore.UpdateDraftOutcome, error)
	ChangeVotingStatus(ctx context.Context, id string, from, to voting.Status, now time.Time) (bool, error)
	DeleteDraftVoting(ctx context.Context, id string) (bool, error)
	ListVotingBallots(ctx context.Context, votingID string) ([]voting.VoterSource, error)
	CountVoteChoices(ctx context.Context, votingID string) ([]voting.VoteCountRow, error)
	SumSharesByQuestionChoice(ctx context.Context, votingID string) ([]voting.ShareRow, float64, error)
	SumHoaShares(ctx context.Context, hoaID string) (votingstore.HoaShares, error)
	CountHoaApartments(ctx context.Context, hoaID string) (int, error)
	ListEligibleVoters(ctx context.Context, hoaID, votingID string) ([]voting.EligibleVoterSource, error)
	ListEligibleRecipients(ctx context.Context, hoaID string, userIDs []string) ([]votingstore.Recipient, error)
	ListMeetingApartments(ctx context.Context, hoaID, votingID, search string) ([]voting.OwnedApartment, error)
	AddMeetingBallot(ctx context.Context, votingID, hoaID, apartmentID string, answers voting.Answers, readAt, now time.Time) (string, votingstore.AddMeetingBallotResult, error)
	DeleteMeetingBallot(ctx context.Context, votingID, ballotOrApartmentID string) (bool, error)
	FindRecentConfirmation(ctx context.Context, userID string, since time.Time) (*time.Time, error)
	SaveConfirmation(ctx context.Context, votingID, userID, tokenHash string, answers voting.BallotAnswers, expiresAt time.Time) (string, error)
	FindConfirmationByTokenHash(ctx context.Context, tokenHash string) (*votingstore.Confirmation, error)
	DeleteConfirmation(ctx context.Context, id string) error
	CastBallots(ctx context.Context, confirmationID, votingID, hoaID, userID string, answers voting.BallotAnswers, now time.Time) (int, votingstore.CastResult, error)
}

// Accounts reads the access fields and the address of an account.
type Accounts interface {
	FindAccess(ctx context.Context, userID string) (*auth.Access, error)
	FindContact(ctx context.Context, userID string) (*voting.AccountContact, error)
}

// Mailer sends the voting e-mails.
type Mailer interface {
	SendVoteConfirmation(ctx context.Context, to, token, votingTitle string, ballots []email.BallotSummary, validForMinutes int, name string) email.Result
	SendVotingNotification(ctx context.Context, to, votingID, votingTitle, hoaName, endsAt, name string) email.Result
}

// Service runs the voting flows.
type Service struct {
	Votings  Votings
	Accounts Accounts
	Mail     Mailer
	// Metrics counts the voting lifecycle; nil records nothing.
	Metrics *telemetry.VotingMetrics
	Logger  func(module string) *zap.Logger
}

// CountAwaiting counts the open votings that wait for a ballot of the user.
// Only an approved account sees votings: for any other the second result is
// false and nothing is counted.
func (s *Service) CountAwaiting(ctx context.Context, userID string, now time.Time) (int, bool, error) {
	access, err := s.Accounts.FindAccess(ctx, userID)
	if err != nil || !auth.IsApprovedAccount(access) {
		return 0, false, err
	}
	count, err := s.Votings.CountAwaiting(ctx, userID, now)
	return count, err == nil, err
}

func (s *Service) approved(ctx context.Context, userID string) (bool, error) {
	access, err := s.Accounts.FindAccess(ctx, userID)
	if err != nil {
		return false, err
	}
	return auth.IsApprovedAccount(access), nil
}

func (s *Service) logFailed(ctx context.Context, err error) {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleVoting)).Error(msgFailed, zap.Error(err))
	}
}

func failed[T any](ctx context.Context, s *Service, err error, message string) sharedusecase.Result[T] {
	s.logFailed(ctx, err)
	return sharedusecase.Result[T]{Code: sharedusecase.CodeFailed, Message: message}
}

func forbidden[T any]() sharedusecase.Result[T] {
	return sharedusecase.Result[T]{Code: CodeForbidden, Message: msgForbidden}
}

func invalid[T any](message string) sharedusecase.Result[T] {
	return sharedusecase.Invalid[T](message)
}

func notFound[T any]() sharedusecase.Result[T] {
	return sharedusecase.NotFound[T](msgNotFound)
}
