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
	_                   struct{} `description:"Apartment row for administration: address parts, owner, e-mail, share, assignees and audit dates."`
	ID                  string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ExternalOwnerID     string   `json:"externalOwnerId" description:"External identifier of the apartment's owner in the legacy export; empty when unknown." example:"WL-77" required:"true"`
	ExternalApartmentID string   `json:"externalApartmentId" description:"External identifier of the apartment in the legacy export; empty for apartments created in this system." example:"A-1042" required:"true"`
	Owner               *string  `json:"owner" description:"Owner of the apartment as exported (name or external owner key); empty when unknown." example:"Jan Kowalski" required:"true"`
	Email               *string  `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
	Address             *string  `json:"address" description:"Full postal address of the apartment, for example 'Lipowa 5/1'; never empty for a stored apartment." example:"Lipowa 5/1" required:"true"`
	Building            *string  `json:"building" description:"Building part of the address (street and building number, for example 'Lipowa 5'); never empty." example:"Lipowa 5" required:"true"`
	Number              string   `json:"number" description:"Apartment number part of the address (for example '5/1'); never empty." example:"5/1" required:"true"`
	PostalCode          *string  `json:"postalCode" description:"Postal code of the apartment address (for example '00-001'); empty when the export has none." example:"00-001" required:"true"`
	City                *string  `json:"city" description:"City of the apartment address; never empty for a stored apartment." example:"Warszawa" required:"true"`
	ShareRatio          *float64 `json:"shareRatio" description:"Apartment's share in the community as a fraction between 0 and 1, computed by the database; null for a denominator of zero or less." example:"0.0423" required:"true"`
	IsActive            bool     `json:"isActive" description:"True when the apartment is active and visible to its tenant; inactive apartments are hidden from tenants." example:"true" required:"true"`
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
	_          struct{} `description:"Association summary with apartment counts, next to an apartment row."`
	ID         string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ExternalID string   `json:"externalId" description:"External identifier of the association in the legacy export; empty for associations created in this system." example:"TEST01" required:"true"`
	Name       string   `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
}

// HoaNoticeDto is an association with the header and footer of its notices.
type HoaNoticeDto struct {
	_ struct{} `description:"Association header/footer notices shown on the tenant dashboard; null when a notice is not set."`
	HoaSummaryDto
	Header *string `json:"header" description:"Header notice text of the association shown on tenant views; null when the association sets no header." example:"Ważne: od stycznia zmieniają się stawki zaliczek" required:"true"`
	Footer *string `json:"footer" description:"Footer notice text of the association shown on tenant views; null when the association sets no footer." example:"Dyżury administracji: poniedziałek 16:00-18:00" required:"true"`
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
	_     struct{} `description:"Account assigned to an apartment: id, name, e-mail and role."`
	ID    string   `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name  *string  `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
	Email string   `json:"email" description:"E-mail address of the account, normalised to lower case; the identity of the account." example:"jan.kowalski@example.pl" required:"true"`
}

// NotificationDto is a charge notification line as the browser receives it.
type NotificationDto struct {
	_           struct{}        `description:"Dashboard charge notification of an apartment (period, quantity, unit price and total in PLN)."`
	ID          string          `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	LineNo      int             `json:"lineNo" description:"Line number of the row on the printed settlement (1-based), used to reconcile the import with the printout." example:"3" required:"true"`
	Description string          `json:"description" example:"Zaliczka na media" required:"true" description:"Description of the charge notification, for example the utility it covers."`
	Quantity    decimal.Decimal `json:"quantity" description:"Quantity of the charge in its unit (for example m², m³ or a flat month); a decimal string." example:"52.40" required:"true"`
	Unit        string          `json:"unit" description:"Unit of the quantity (for example m², m³, kWh or 'szt.'); empty when the charge is flat." example:"m³" required:"true"`
	UnitPrice   decimal.Decimal `json:"unitPrice" description:"Price per unit in PLN as a decimal string; positive is charged to the apartment." example:"4.85" required:"true"`
	TotalAmount decimal.Decimal `json:"totalAmount" description:"Total amount in PLN as a decimal string; positive is charged, except on payment summaries where positive means paid by the tenant." example:"1250.00" required:"true"`
	CreatedAt   isotime.Time    `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt   isotime.Time    `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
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
	HomeownersAssociation HoaSummaryDto           `json:"homeownersAssociation" required:"true" description:"The homeowners' association the apartment belongs to, with its notice text."`
	User                  *AssignedUserDto        `json:"user" required:"true" description:"The account assigned to the apartment; null when the apartment is unassigned."`
	Charges               []charges.PeriodItemDto `json:"charges" required:"true" description:"Charges of the apartment grouped by period; empty when none were imported."`
	ChargeNotifications   []NotificationDto       `json:"chargeNotifications" required:"true" description:"Charge notifications of the apartment, newest period first; empty when none were imported."`
	Payments              []payments.Dto          `json:"payments" required:"true" description:"Payment records of the apartment by year; empty when none were imported."`
	ValidFrom             *isotime.Time           `json:"validFrom" description:"First day from which the detail view is valid, as a UTC ISO date-time; null when unbounded." example:"2025-01-01T00:00:00.000Z" required:"true"`
	ValidTo               *isotime.Time           `json:"validTo" description:"Last day for which the detail view is valid, as a UTC ISO date-time; null when unbounded." example:"2025-12-31T00:00:00.000Z" required:"true"`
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
