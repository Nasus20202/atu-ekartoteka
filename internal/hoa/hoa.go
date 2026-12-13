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
	_                     struct{}      `description:"One row of an association or voting list with counts sized by the row's data."`
	ID                    string        `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ExternalID            string        `json:"externalId" description:"External identifier of the association in the legacy export; empty for associations created in this system." example:"TEST01" required:"true"`
	Name                  string        `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	ApartmentCount        int           `json:"apartmentCount" description:"Number of apartments in the group; a count, never negative." example:"3" required:"true"`
	ApartmentsDataDate    *isotime.Time `json:"apartmentsDataDate" description:"Date (UTC ISO date-time) of the last apartments import for the association; null when apartments were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	ChargesDataDate       *isotime.Time `json:"chargesDataDate" description:"Date (UTC ISO date-time) of the last charges import for the association; null when charges were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	NotificationsDataDate *isotime.Time `json:"notificationsDataDate" description:"Date (UTC ISO date-time) of the last notifications import for the association; null when never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	CreatedAt             isotime.Time  `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt             isotime.Time  `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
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
