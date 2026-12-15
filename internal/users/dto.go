package users

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// DtoSource is a user, with its apartments when they were loaded.
type DtoSource struct {
	ID                 string
	Email              string
	Name               *string
	Role               Role
	Status             Status
	EmailVerified      bool
	MustChangePassword bool
	CreatedAt          time.Time
	UpdatedAt          time.Time
	// Apartments is nil when the apartments were not loaded.
	Apartments []apartments.Apartment
}

// Dto is a user as the browser receives it; apartments is omitted when they were not loaded.
type Dto struct {
	ID                 string                   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Email              string                   `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	Name               *string                  `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Role               Role                     `json:"role" example:"TENANT" enum:"ADMIN,TENANT" required:"true" description:"Role of the account: ADMIN or TENANT."`
	Status             Status                   `json:"status" example:"APPROVED" enum:"PENDING,APPROVED,REJECTED" required:"true" description:"Approval status of the account: PENDING, APPROVED or REJECTED."`
	EmailVerified      bool                     `json:"emailVerified" description:"True when the account's e-mail address has been confirmed through the verification link." example:"true" required:"true"`
	MustChangePassword bool                     `json:"mustChangePassword" description:"True when the account must set a new password at next sign-in (initial or forced change); authorization always re-reads this from the database." example:"true" required:"true"`
	CreatedAt          isotime.Time             `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt          isotime.Time             `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	Apartments         *[]apartments.SummaryDto `json:"apartments,omitempty" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none."`
}

// ToDto maps a user.
func ToDto(user DtoSource) Dto {
	dto := Dto{
		ID: user.ID, Email: user.Email, Name: user.Name, Role: user.Role, Status: user.Status,
		EmailVerified: user.EmailVerified, MustChangePassword: user.MustChangePassword,
		CreatedAt: isotime.Time(user.CreatedAt), UpdatedAt: isotime.Time(user.UpdatedAt),
	}
	if user.Apartments != nil {
		summaries := make([]apartments.SummaryDto, len(user.Apartments))
		for index, apartment := range user.Apartments {
			summaries[index] = apartments.ToSummaryDto(apartment)
		}
		dto.Apartments = &summaries
	}
	return dto
}
