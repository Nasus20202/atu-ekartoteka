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
	Address  *string `json:"address"`
	Building *string `json:"building"`
	Number   string  `json:"number"`
}

// VoterDto is a ballot of the admin's voter list.
type VoterDto struct {
	BallotID    string           `json:"ballotId"`
	Owner       string           `json:"owner"`
	AccountName *string          `json:"accountName"`
	VoterEmail  *string          `json:"voterEmail"`
	FromMeeting bool             `json:"fromMeeting"`
	Apartment   ApartmentAddress `json:"apartment"`
	Share       *float64         `json:"share"`
	VotedAt     isotime.Time     `json:"votedAt"`
	Answers     Answers          `json:"answers"`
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
	ID          string   `json:"id"`
	Apartment   string   `json:"apartment"`
	Share       *float64 `json:"share"`
	FromMeeting bool     `json:"fromMeeting"`
	Answers     Answers  `json:"answers"`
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
