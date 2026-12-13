package apartments

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// SummaryDto is the summary of an apartment of the admin lists.
type SummaryDto struct {
	ID                  string   `json:"id"`
	ExternalOwnerID     string   `json:"externalOwnerId"`
	ExternalApartmentID string   `json:"externalApartmentId"`
	Owner               *string  `json:"owner"`
	Email               *string  `json:"email"`
	Address             *string  `json:"address"`
	Building            *string  `json:"building"`
	Number              string   `json:"number"`
	PostalCode          *string  `json:"postalCode"`
	City                *string  `json:"city"`
	ShareRatio          *float64 `json:"shareRatio"`
	IsActive            bool     `json:"isActive"`
}

// ToSummaryDto maps an apartment to its summary.
func ToSummaryDto(apartment Apartment) SummaryDto {
	return SummaryDto{
		ID: apartment.ID, ExternalOwnerID: apartment.ExternalOwnerID, ExternalApartmentID: apartment.ExternalApartmentID,
		Owner: apartment.Owner, Email: apartment.Email, Address: apartment.Address, Building: apartment.Building,
		Number: apartment.Number, PostalCode: apartment.PostalCode, City: apartment.City,
		ShareRatio: apartment.ShareRatio, IsActive: apartment.IsActive,
	}
}

// HoaSummaryDto names an association.
type HoaSummaryDto struct {
	ID         string `json:"id"`
	ExternalID string `json:"externalId"`
	Name       string `json:"name"`
}

// HoaNoticeDto is an association with the header and footer of its notices.
type HoaNoticeDto struct {
	HoaSummaryDto
	Header *string `json:"header"`
	Footer *string `json:"footer"`
}

// ToHoaSummaryDto maps an association to its summary.
func ToHoaSummaryDto(association hoa.HomeownersAssociation) HoaSummaryDto {
	return HoaSummaryDto{ID: association.ID, ExternalID: association.ExternalID, Name: association.Name}
}

// ToHoaNoticeDto maps an association with the header and footer of its notices.
func ToHoaNoticeDto(association hoa.HomeownersAssociation) HoaNoticeDto {
	return HoaNoticeDto{HoaSummaryDto: ToHoaSummaryDto(association), Header: association.Header, Footer: association.Footer}
}

// AssignedUserDto is the account an apartment is assigned to.
type AssignedUserDto struct {
	ID    string  `json:"id"`
	Name  *string `json:"name"`
	Email string  `json:"email"`
}

// NotificationDto is a charge notification line as the browser receives it.
type NotificationDto struct {
	ID          string          `json:"id"`
	LineNo      int             `json:"lineNo"`
	Description string          `json:"description"`
	Quantity    decimal.Decimal `json:"quantity"`
	Unit        string          `json:"unit"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
	CreatedAt   isotime.Time    `json:"createdAt"`
	UpdatedAt   isotime.Time    `json:"updatedAt"`
}

// ToNotificationDto maps a charge notification line.
func ToNotificationDto(notification charges.Notification) NotificationDto {
	return NotificationDto{
		ID: notification.ID, LineNo: notification.LineNo, Description: notification.Description,
		Quantity: notification.Quantity, Unit: notification.Unit, UnitPrice: notification.UnitPrice,
		TotalAmount: notification.TotalAmount,
		CreatedAt:   isotime.Time(notification.CreatedAt), UpdatedAt: isotime.Time(notification.UpdatedAt),
	}
}

// DetailSource is an apartment with everything the admin detail shows.
type DetailSource struct {
	Apartment             Apartment
	HomeownersAssociation hoa.HomeownersAssociation
	User                  *AssignedUserDto
	Charges               []charges.Charge
	ChargeNotifications   []charges.Notification
	Payments              []payments.Payment
}

// DetailDto is the admin detail of an apartment.
type DetailDto struct {
	SummaryDto
	HomeownersAssociation HoaSummaryDto           `json:"homeownersAssociation"`
	User                  *AssignedUserDto        `json:"user"`
	Charges               []charges.PeriodItemDto `json:"charges"`
	ChargeNotifications   []NotificationDto       `json:"chargeNotifications"`
	Payments              []payments.Dto          `json:"payments"`
	ValidFrom             *isotime.Time           `json:"validFrom"`
	ValidTo               *isotime.Time           `json:"validTo"`
}

// ToDetailDto maps the admin detail of an apartment.
func ToDetailDto(source DetailSource) DetailDto {
	dto := DetailDto{
		SummaryDto:            ToSummaryDto(source.Apartment),
		HomeownersAssociation: ToHoaSummaryDto(source.HomeownersAssociation),
		User:                  source.User,
		Charges:               make([]charges.PeriodItemDto, len(source.Charges)),
		ChargeNotifications:   make([]NotificationDto, len(source.ChargeNotifications)),
		Payments:              make([]payments.Dto, len(source.Payments)),
		ValidFrom:             isotime.Ptr(source.Apartment.ValidFrom),
		ValidTo:               isotime.Ptr(source.Apartment.ValidTo),
	}
	for index, charge := range source.Charges {
		dto.Charges[index] = charges.ToPeriodItemDto(charge)
	}
	for index, notification := range source.ChargeNotifications {
		dto.ChargeNotifications[index] = ToNotificationDto(notification)
	}
	for index, payment := range source.Payments {
		dto.Payments[index] = payments.ToPdfDto(payment)
	}
	return dto
}
