package dashboard

import (
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// HoaNoticeDto is an association with the header and footer of its notices.
type HoaNoticeDto struct {
	ID     string  `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name   string  `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Header *string `json:"header" description:"Header notice text of the association shown on tenant views; null when the association sets no header." example:"Ważne: od stycznia zmieniają się stawki zaliczek" required:"true"`
	Footer *string `json:"footer" description:"Footer notice text of the association shown on tenant views; null when the association sets no footer." example:"Dyżury administracji: poniedziałek 16:00-18:00" required:"true"`
}

// ToHoaNoticeDto maps an association to its notice DTO.
func ToHoaNoticeDto(association hoa.HomeownersAssociation) HoaNoticeDto {
	return HoaNoticeDto{ID: association.ID, Name: association.Name, Header: association.Header, Footer: association.Footer}
}

// HoaFullDto is an association as the overview and detail loads returned it.
type HoaFullDto struct {
	_                     struct{}      `description:"Full homeowners' association record: external id, notice header/footer, last data-import dates and audit timestamps (UTC)."`
	ID                    string        `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ExternalID            string        `json:"externalId" description:"External identifier of the association in the legacy export; empty for associations created in this system." example:"TEST01" required:"true"`
	Name                  string        `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Wspólnota Mieszkaniowa Lipowa" required:"true"`
	Header                *string       `json:"header" description:"Header notice text of the association shown on tenant views; null when the association sets no header." example:"Ważne: od stycznia zmieniają się stawki zaliczek" required:"true"`
	Footer                *string       `json:"footer" description:"Footer notice text of the association shown on tenant views; null when the association sets no footer." example:"Dyżury administracji: poniedziałek 16:00-18:00" required:"true"`
	ApartmentsDataDate    *isotime.Time `json:"apartmentsDataDate" description:"Date (UTC ISO date-time) of the last apartments import for the association; null when apartments were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	ChargesDataDate       *isotime.Time `json:"chargesDataDate" description:"Date (UTC ISO date-time) of the last charges import for the association; null when charges were never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	NotificationsDataDate *isotime.Time `json:"notificationsDataDate" description:"Date (UTC ISO date-time) of the last notifications import for the association; null when never imported." example:"2025-01-15T10:30:00.000Z" required:"true"`
	CreatedAt             isotime.Time  `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt             isotime.Time  `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
}

// ToHoaFullDto maps an association to its full DTO.
func ToHoaFullDto(association hoa.HomeownersAssociation) HoaFullDto {
	return HoaFullDto{
		ID: association.ID, ExternalID: association.ExternalID, Name: association.Name,
		Header: association.Header, Footer: association.Footer,
		ApartmentsDataDate: isotime.Ptr(association.ApartmentsDataDate), ChargesDataDate: isotime.Ptr(association.ChargesDataDate),
		NotificationsDataDate: isotime.Ptr(association.NotificationsDataDate),
		CreatedAt:             isotime.Time(association.CreatedAt), UpdatedAt: isotime.Time(association.UpdatedAt),
	}
}
