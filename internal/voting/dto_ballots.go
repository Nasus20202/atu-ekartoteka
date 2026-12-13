package voting

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
)

// Vote is one answer of a ballot.
type Vote struct {
	QuestionID string
	Choice     Choice
}

func toAnswers(votes []Vote) Answers {
	answers := make(Answers, len(votes))
	for _, vote := range votes {
		answers[vote.QuestionID] = vote.Choice
	}
	return answers
}

// VoterAccount is the account that cast a ballot.
type VoterAccount struct {
	Name  *string
	Email string
}

// VoterApartment is the apartment of a ballot, as the admin sees it.
type VoterApartment struct {
	Owner      *string
	Address    *string
	Building   *string
	Number     string
	ShareRatio *float64
}

// VoterSource is a ballot of the admin's voter list.
type VoterSource struct {
	ID        string
	CreatedAt time.Time
	// User is nil for a ballot cast at a meeting.
	User      *VoterAccount
	Apartment VoterApartment
	Votes     []Vote
}

// ApartmentAddress is the address of a voted apartment.
type ApartmentAddress struct {
	_        struct{} `description:"Address of a voting apartment, for meeting ballots."`
	Address  *string  `json:"address" description:"Full postal address of the apartment, for example 'Lipowa 5/1'; never empty for a stored apartment." example:"Lipowa 5/1" required:"true"`
	Building *string  `json:"building" description:"Building part of the address (street and building number, for example 'Lipowa 5'); never empty." example:"Lipowa 5" required:"true"`
	Number   string   `json:"number" description:"Apartment number part of the address (for example '5/1'); never empty." example:"5/1" required:"true"`
}

// VoterDto is a ballot of the admin's voter list.
type VoterDto struct {
	_           struct{}         `description:"One eligible voter of a voting: account, apartment, share and ballot state."`
	BallotID    string           `json:"ballotId" description:"cuid2 identifier of the ballot cast by this voter; null when the voter has not cast one." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Owner       string           `json:"owner" description:"Owner of the apartment as exported (name or external owner key); empty when unknown." example:"Jan Kowalski" required:"true"`
	AccountName *string          `json:"accountName" description:"Display name of the account that owns the apartment; empty when the apartment is unassigned." example:"Jan Kowalski" required:"true"`
	VoterEmail  *string          `json:"voterEmail" description:"E-mail address the voter was notified at; empty when the voter has no account e-mail." example:"jan.kowalski@example.pl" required:"true"`
	FromMeeting bool             `json:"fromMeeting" description:"True when the ballot was cast at the meeting (recorded by an administrator) rather than online by the voter." example:"true" required:"true"`
	Apartment   ApartmentAddress `json:"apartment" required:"true" description:"The apartment the voter votes for, with its address."`
	Share       *float64         `json:"share" description:"Share of the voter's apartment in the community as a fraction between 0 and 1; null when the share denominator is zero or unknown." example:"0.0423" required:"true"`
	VotedAt     isotime.Time     `json:"votedAt" description:"Date-time (UTC ISO 8601) when this voter cast the ballot; null when no ballot was cast." example:"2025-01-15T10:30:00.000Z" required:"true"`
	Answers     Answers          `json:"answers" required:"true" description:"The voter's answers by apartment id, then question id; empty before the voter has voted."`
}

// ToVoterDto maps a ballot of the voter list.
func ToVoterDto(ballot VoterSource) VoterDto {
	apartment := ballot.Apartment
	owner := unknownOwner
	if apartment.Owner != nil {
		owner = *apartment.Owner
	}
	dto := VoterDto{
		BallotID:    ballot.ID,
		Owner:       owner,
		FromMeeting: ballot.User == nil,
		Apartment: ApartmentAddress{
			Address: apartment.Address, Building: apartment.Building, Number: apartment.Number,
		},
		Share:   apartment.ShareRatio,
		VotedAt: isotime.Time(ballot.CreatedAt),
		Answers: toAnswers(ballot.Votes),
	}
	if ballot.User != nil {
		dto.AccountName = ballot.User.Name
		dto.VoterEmail = &ballot.User.Email
	}
	return dto
}

// OwnBallotSource is a ballot of the signed-in tenant.
type OwnBallotSource struct {
	ID        string
	UserID    *string
	Apartment labels.Apartment
	// ShareRatio is the apartment's udział as a ratio of the whole.
	ShareRatio *float64
	Votes      []Vote
}

// OwnBallotDto is a ballot of the signed-in tenant.
type OwnBallotDto struct {
	_           struct{} `description:"The caller's own ballot in a voting: answers per question and the apartment share."`
	ID          string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Apartment   string   `json:"apartment" example:"Lipowa 5/1" required:"true" description:"The apartment the ballot was cast for, shown as its address."`
	Share       *float64 `json:"share" description:"Apartment's share in the community as a fraction between 0 and 1 (numerator/denominator); null when the denominator is zero or unknown." example:"0.0423" required:"true"`
	FromMeeting bool     `json:"fromMeeting" description:"True when the ballot was cast at the meeting (recorded by an administrator) rather than online by the voter." example:"true" required:"true"`
	Answers     Answers  `json:"answers" required:"true" description:"The caller's own answers by apartment id, then question id."`
}

// ToOwnBallotDto maps a ballot of the signed-in tenant.
func ToOwnBallotDto(ballot OwnBallotSource) OwnBallotDto {
	return OwnBallotDto{
		ID:          ballot.ID,
		Apartment:   labels.FormatApartment(ballot.Apartment),
		Share:       ballot.ShareRatio,
		FromMeeting: ballot.UserID == nil,
		Answers:     toAnswers(ballot.Votes),
	}
}
