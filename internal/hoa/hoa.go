// Package hoa holds the homeowners association model, the display order and its DTOs.
package hoa

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// HomeownersAssociation is a homeowners association (wspólnota).
type HomeownersAssociation struct {
	ID         string
	ExternalID string
	Name       string
	Header     *string
	Footer     *string

	ApartmentsDataDate    *time.Time
	ChargesDataDate       *time.Time
	NotificationsDataDate *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListItemSource is an association with its apartment count.
type ListItemSource struct {
	ID                    string
	ExternalID            string
	Name                  string
	ApartmentCount        int
	ApartmentsDataDate    *time.Time
	ChargesDataDate       *time.Time
	NotificationsDataDate *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// ListItemDto is an association in the admin list.
type ListItemDto struct {
	ID                    string        `json:"id"`
	ExternalID            string        `json:"externalId"`
	Name                  string        `json:"name"`
	ApartmentCount        int           `json:"apartmentCount"`
	ApartmentsDataDate    *isotime.Time `json:"apartmentsDataDate"`
	ChargesDataDate       *isotime.Time `json:"chargesDataDate"`
	NotificationsDataDate *isotime.Time `json:"notificationsDataDate"`
	CreatedAt             isotime.Time  `json:"createdAt"`
	UpdatedAt             isotime.Time  `json:"updatedAt"`
}

// ToListItemDto maps an association of the admin list.
func ToListItemDto(hoa ListItemSource) ListItemDto {
	return ListItemDto{
		ID:                    hoa.ID,
		ExternalID:            hoa.ExternalID,
		Name:                  hoa.Name,
		ApartmentCount:        hoa.ApartmentCount,
		ApartmentsDataDate:    isotime.Ptr(hoa.ApartmentsDataDate),
		ChargesDataDate:       isotime.Ptr(hoa.ChargesDataDate),
		NotificationsDataDate: isotime.Ptr(hoa.NotificationsDataDate),
		CreatedAt:             isotime.Time(hoa.CreatedAt),
		UpdatedAt:             isotime.Time(hoa.UpdatedAt),
	}
}
