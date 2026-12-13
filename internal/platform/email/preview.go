package email

import (
	"encoding/json"
	"fmt"
)

// Names of the messages accepted by PreviewMessage.
const (
	PreviewVerification       = "verification"
	PreviewPasswordReset      = "passwordReset"
	PreviewAccountApproved    = "accountApproved"
	PreviewAccountActivation  = "accountActivation"
	PreviewNewUserAdmin       = "newUserAdmin"
	PreviewVoteConfirmation   = "voteConfirmation"
	PreviewVotingNotification = "votingNotification"
)

// PreviewArgs are the JSON arguments of every message; unused ones are ignored.
type PreviewArgs struct {
	Token            string          `json:"token"`
	Name             string          `json:"name"`
	Email            string          `json:"email"`
	TempPassword     string          `json:"tempPassword"`
	UserEmail        string          `json:"userEmail"`
	UserName         string          `json:"userName"`
	RegistrationDate string          `json:"registrationDate"`
	VotingID         string          `json:"votingId"`
	VotingTitle      string          `json:"votingTitle"`
	HoaName          string          `json:"hoaName"`
	EndsAt           string          `json:"endsAt"`
	Ballots          []BallotSummary `json:"ballots"`
	ValidForMinutes  int             `json:"validForMinutes"`
}

// PreviewMessage builds the named message from JSON arguments.
func PreviewMessage(name string, raw []byte) (Content, error) {
	var a PreviewArgs
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &a); err != nil {
			return Content{}, fmt.Errorf("decode arguments: %w", err)
		}
	}
	return BuildPreview(name, a)
}

// BuildPreview builds the named message from decoded arguments.
func BuildPreview(name string, a PreviewArgs) (Content, error) {
	switch name {
	case PreviewVerification:
		return VerificationMessage(a.Token, a.Name)
	case PreviewPasswordReset:
		return PasswordResetMessage(a.Token, a.Name)
	case PreviewAccountApproved:
		return AccountApprovedMessage(a.Name)
	case PreviewAccountActivation:
		return AccountActivationMessage(a.Email, a.TempPassword, a.Name)
	case PreviewNewUserAdmin:
		return NewUserAdminMessage(a.UserEmail, a.UserName, a.RegistrationDate)
	case PreviewVoteConfirmation:
		return VoteConfirmationMessage(a.Token, a.VotingTitle, a.Ballots, a.ValidForMinutes, a.Name)
	case PreviewVotingNotification:
		return VotingNotificationMessage(a.VotingID, a.VotingTitle, a.HoaName, a.EndsAt, a.Name)
	}
	return Content{}, fmt.Errorf("unknown message %q", name)
}
