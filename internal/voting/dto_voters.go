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
	ID    string `json:"id"`
	Label string `json:"label"`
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
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Email      string            `json:"email"`
	Apartments []ApartmentOption `json:"apartments"`
	// HasVoted is true once every one of the voter's apartments has a ballot.
	HasVoted bool `json:"hasVoted"`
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
	ID                  string        `json:"id"`
	Title               string        `json:"title"`
	Status              Status        `json:"status"`
	EndsAt              *isotime.Time `json:"endsAt"`
	HoaName             string        `json:"hoaName"`
	QuestionCount       int           `json:"questionCount"`
	ApartmentCount      int           `json:"apartmentCount"`
	VotedApartmentCount int           `json:"votedApartmentCount"`
	// Open is true while the voting is active and before its deadline.
	Open bool `json:"open"`
	// AwaitingVote is an open voting in which at least one of the user's apartments has not voted.
	AwaitingVote bool `json:"awaitingVote"`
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
