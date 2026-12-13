// Package charges holds the charge models and their DTOs.
package charges

import (
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// Charge is a charge line of an apartment for a period.
type Charge struct {
	ID             string
	ExternalLineNo int
	ApartmentID    string
	DateFrom       time.Time
	DateTo         time.Time
	// Period is "YYYYMM".
	Period      string
	Description string
	Quantity    decimal.Decimal
	Unit        string
	UnitPrice   decimal.Decimal
	TotalAmount decimal.Decimal
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Notification is a line of a charge notification (zawiadomienie o opłatach).
type Notification struct {
	ID          string
	LineNo      int
	ApartmentID string
	Description string
	Quantity    decimal.Decimal
	Unit        string
	UnitPrice   decimal.Decimal
	TotalAmount decimal.Decimal
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Display is a charge as the pages show it.
type Display struct {
	ID          string
	Description string
	Quantity    decimal.Decimal
	Unit        string
	UnitPrice   decimal.Decimal
	TotalAmount decimal.Decimal
	DateFrom    time.Time
	DateTo      time.Time
}

// DisplayDto is a charge as the browser receives it.
type DisplayDto struct {
	ID          string          `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Description string          `json:"description" required:"true" description:"Description of the charge, for example the utility or the fee." example:"Zaliczka na media"`
	Quantity    decimal.Decimal `json:"quantity" description:"Quantity of the charge in its unit (for example m², m³ or a flat month); a decimal string." example:"52.40" required:"true"`
	Unit        string          `json:"unit" description:"Unit of the quantity (for example m², m³, kWh or 'szt.'); empty when the charge is flat." example:"m³" required:"true"`
	UnitPrice   decimal.Decimal `json:"unitPrice" description:"Price per unit in PLN as a decimal string; positive is charged to the apartment." example:"4.85" required:"true"`
	TotalAmount decimal.Decimal `json:"totalAmount" description:"Total amount in PLN as a decimal string; positive is charged, except on payment summaries where positive means paid by the tenant." example:"1250.00" required:"true"`
	DateFrom    isotime.Time    `json:"dateFrom" required:"true" description:"Start of the charge's period, as an ISO date-time in UTC." example:"2025-01-01T00:00:00.000Z"`
	DateTo      isotime.Time    `json:"dateTo" required:"true" description:"End of the charge's period, as an ISO date-time in UTC." example:"2025-01-31T00:00:00.000Z"`
}

// PdfItemDto is a charge line of a PDF: no dates.
type PdfItemDto struct {
	ID          string          `json:"id"`
	Description string          `json:"description"`
	Quantity    decimal.Decimal `json:"quantity"`
	Unit        string          `json:"unit"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
}

// PeriodItemDto is a charge of the apartment detail, with its period.
type PeriodItemDto struct {
	DisplayDto
	Period string `json:"period" description:"Accounting period in YYYYMM format (Europe/Warsaw), for example '202501' for January 2025." example:"202501" required:"true"`
}

// ToDisplayDto maps a charge for the pages.
func ToDisplayDto(charge Display) DisplayDto {
	return DisplayDto{
		ID: charge.ID, Description: charge.Description, Quantity: charge.Quantity, Unit: charge.Unit,
		UnitPrice: charge.UnitPrice, TotalAmount: charge.TotalAmount,
		DateFrom: isotime.Time(charge.DateFrom), DateTo: isotime.Time(charge.DateTo),
	}
}

// ToPdfItemDto drops the dates of a charge for the PDF props.
func ToPdfItemDto(charge DisplayDto) PdfItemDto {
	return PdfItemDto{
		ID: charge.ID, Description: charge.Description, Quantity: charge.Quantity, Unit: charge.Unit,
		UnitPrice: charge.UnitPrice, TotalAmount: charge.TotalAmount,
	}
}

// ToPeriodItemDto maps a charge of the apartment detail.
func ToPeriodItemDto(charge Charge) PeriodItemDto {
	return PeriodItemDto{
		DisplayDto: ToDisplayDto(Display{
			ID: charge.ID, Description: charge.Description, Quantity: charge.Quantity, Unit: charge.Unit,
			UnitPrice: charge.UnitPrice, TotalAmount: charge.TotalAmount, DateFrom: charge.DateFrom, DateTo: charge.DateTo,
		}),
		Period: charge.Period,
	}
}
