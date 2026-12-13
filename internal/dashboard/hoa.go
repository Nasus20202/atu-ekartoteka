package dashboard

import (
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// HoaNoticeDto is an association with the header and footer of its notices.
type HoaNoticeDto struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Header *string `json:"header"`
	Footer *string `json:"footer"`
}

// ToHoaNoticeDto maps an association to its notice DTO.
func ToHoaNoticeDto(association hoa.HomeownersAssociation) HoaNoticeDto {
	return HoaNoticeDto{ID: association.ID, Name: association.Name, Header: association.Header, Footer: association.Footer}
}

// HoaFullDto is an association as the overview and detail loads returned it.
type HoaFullDto struct {
	ID                    string        `json:"id"`
	ExternalID            string        `json:"externalId"`
	Name                  string        `json:"name"`
	Header                *string       `json:"header"`
	Footer                *string       `json:"footer"`
	ApartmentsDataDate    *isotime.Time `json:"apartmentsDataDate"`
	ChargesDataDate       *isotime.Time `json:"chargesDataDate"`
	NotificationsDataDate *isotime.Time `json:"notificationsDataDate"`
	CreatedAt             isotime.Time  `json:"createdAt"`
	UpdatedAt             isotime.Time  `json:"updatedAt"`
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
