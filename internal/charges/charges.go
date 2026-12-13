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
	ID          string          `json:"id"`
	Description string          `json:"description"`
	Quantity    decimal.Decimal `json:"quantity"`
	Unit        string          `json:"unit"`
	UnitPrice   decimal.Decimal `json:"unitPrice"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
	DateFrom    isotime.Time    `json:"dateFrom"`
	DateTo      isotime.Time    `json:"dateTo"`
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
	Period string `json:"period"`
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
