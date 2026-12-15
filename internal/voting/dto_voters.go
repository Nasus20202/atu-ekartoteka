package voting

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/labels"
)

// OwnedApartment is an apartment with its owner, as the pickers list it.
type OwnedApartment struct {
	ID        string
	Owner     *string
	Apartment labels.Apartment
}

// ApartmentOption is an apartment offered to pick, with its label.
type ApartmentOption struct {
	_     struct{} `description:"Apartment option for meeting-ballot entry: id, label and share."`
	ID    string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Label string   `json:"label" description:"Human-readable label (address or meter name) shown in lists and pickers; never empty." example:"Lipowa 5/1" required:"true"`
}

// ToMeetingApartmentDto labels an apartment an admin can enter a ballot for.
func ToMeetingApartmentDto(apartment OwnedApartment) ApartmentOption {
	return ApartmentOption{
		ID:    apartment.ID,
		Label: labels.FormatOwnedApartment(apartment.Apartment, apartment.Owner),
	}
}

// EligibleApartment is an apartment of a voter with whether it has a ballot.
type EligibleApartment struct {
	OwnedApartment
	// HasBallot is true when the apartment's ballot in this voting exists, however it was cast.
	HasBallot bool
}

// EligibleVoterSource is a user who may vote.
type EligibleVoterSource struct {
	ID         string
	Name       *string
	Email      string
	Apartments []EligibleApartment
}

// EligibleVoterDto is a user who may vote.
type EligibleVoterDto struct {
	_          struct{}          `description:"Voter eligible to ballot, with hasVoted flag and apartment share."`
	ID         string            `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name       string            `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Email      string            `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	Apartments []ApartmentOption `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
	// HasVoted is true once every one of the voter's apartments has a ballot.
	HasVoted bool `json:"hasVoted" description:"True when this eligible voter has already cast a ballot." example:"true" required:"true"`
}

// ToEligibleVoterDto maps a user who may vote.
func ToEligibleVoterDto(user EligibleVoterSource) EligibleVoterDto {
	name := user.Email
	if user.Name != nil {
		name = *user.Name
	}
	dto := EligibleVoterDto{
		ID:         user.ID,
		Name:       name,
		Email:      user.Email,
		Apartments: make([]ApartmentOption, 0, len(user.Apartments)),
		HasVoted:   true,
	}
	for _, apartment := range user.Apartments {
		dto.Apartments = append(dto.Apartments, ToMeetingApartmentDto(apartment.OwnedApartment))
		dto.HasVoted = dto.HasVoted && apartment.HasBallot
	}
	return dto
}

// TenantSource is a voting in the tenant's list.
type TenantSource struct {
	ID             string
	Title          string
	Status         Status
	EndsAt         *time.Time
	HoaName        string
	ApartmentCount int
	QuestionCount  int
	BallotCount    int
}

// TenantDto is a voting in the tenant's list.
type TenantDto struct {
	_                   struct{}      `description:"One voting of the tenant list with the caller's ballot state."`
	ID                  string        `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Title               string        `json:"title" description:"Title of the voting or of the settlement line item; never empty in a complete record." example:"Budżet wspólnoty na 2026 rok" required:"true"`
	Status              Status        `json:"status" enum:"DRAFT,ACTIVE,CLOSED,ARCHIVED" example:"ACTIVE" required:"true" description:"Status of the voting: DRAFT, ACTIVE, CLOSED or ARCHIVED."`
	EndsAt              *isotime.Time `json:"endsAt" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Deadline of the voting as an ISO date-time; null when it never closes on its own."`
	HoaName             string        `json:"hoaName" description:"Display name of the homeowners' association (for example 'Wspólnota Lipowa'); never empty." example:"Wspólnota Mieszkaniowa Lipowa" required:"true"`
	QuestionCount       int           `json:"questionCount" description:"Number of questions in the voting; a count, never negative." example:"3" required:"true"`
	ApartmentCount      int           `json:"apartmentCount" description:"Number of apartments in the group; a count, never negative." example:"3" required:"true"`
	VotedApartmentCount int           `json:"votedApartmentCount" description:"Number of apartments whose ballot was cast in the voting; a count, never negative." example:"3" required:"true"`
	// Open is true while the voting is active and before its deadline.
	Open bool `json:"open" example:"true" required:"true" description:"Whether the voting is still open for the caller's ballot."`
	// AwaitingVote is an open voting in which at least one of the user's apartments has not voted.
	AwaitingVote bool `json:"awaitingVote" description:"True when the voting is open and the caller still owes a ballot." example:"true" required:"true"`
}

// ToTenantDto maps a voting of the tenant's list.
func ToTenantDto(voting TenantSource, now time.Time) TenantDto {
	open := IsOpen(voting.Status, voting.EndsAt, now)
	return TenantDto{
		ID:                  voting.ID,
		Title:               voting.Title,
		Status:              voting.Status,
		EndsAt:              isotime.Ptr(voting.EndsAt),
		HoaName:             voting.HoaName,
		QuestionCount:       voting.QuestionCount,
		ApartmentCount:      voting.ApartmentCount,
		VotedApartmentCount: voting.BallotCount,
		Open:                open,
		AwaitingVote:        open && voting.BallotCount < voting.ApartmentCount,
	}
}
