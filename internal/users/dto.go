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
	ID                 string                   `json:"id"`
	Email              string                   `json:"email"`
	Name               *string                  `json:"name"`
	Role               Role                     `json:"role"`
	Status             Status                   `json:"status"`
	EmailVerified      bool                     `json:"emailVerified"`
	MustChangePassword bool                     `json:"mustChangePassword"`
	CreatedAt          isotime.Time             `json:"createdAt"`
	UpdatedAt          isotime.Time             `json:"updatedAt"`
	Apartments         *[]apartments.SummaryDto `json:"apartments,omitempty"`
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
