package payments

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

// Dto is a payment as the browser receives it; amounts are decimal strings.
// The monthly figures are twelve-item arrays, January first.
type Dto struct {
	_                        struct{}              `description:"Payment summary of one apartment for one year: balances and dates in PLN, plus twelve monthly payment amounts (monthPayments) and twelve monthly charge amounts (monthCharges), January first."`
	ID                       string                `json:"id" description:"cuid2 identifier of the apartment of this payment summary." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	ApartmentID              string                `json:"apartmentId" description:"cuid2 identifier of the apartment the payment summary belongs to." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Year                     int                   `json:"year" description:"Calendar year this record belongs to (for example 2025), in Europe/Warsaw time." example:"2025" required:"true"`
	DateFrom                 isotime.Time          `json:"dateFrom" example:"2025-01-15T10:30:00.000Z" required:"true" description:"Start of the period the payment summary covers, as an ISO date-time in UTC."`
	DateTo                   isotime.Time          `json:"dateTo" example:"2025-01-15T10:30:00.000Z" required:"true" description:"End of the period the payment summary covers, as an ISO date-time in UTC."`
	OpeningBalance           decimal.Decimal       `json:"openingBalance" description:"Balance at the start of the year in PLN as a decimal string; positive means owed by the tenant." example:"45.20" required:"true"`
	CalculatedClosingBalance decimal.Decimal       `json:"closingBalance" description:"Closing balance recalculated from the stored rows, in PLN as a decimal string; positive means the tenant still owes that amount." example:"120.60" required:"true"`
	OpeningDebt              decimal.Decimal       `json:"openingDebt" description:"Opening balance shown as debt (amount owed), in PLN as a decimal string; never negative on its own." example:"45.20" required:"true"`
	OpeningSurplus           decimal.Decimal       `json:"openingSurplus" description:"Opening overpayment (credit) in the tenant's favour, in PLN as a decimal string; never negative on its own." example:"0.00" required:"true"`
	Payments                 sharedpayments.Months `json:"monthPayments" description:"Payments in PLN for each month, January first, as twelve decimal strings." required:"true"`
	CalculatedCharges        sharedpayments.Months `json:"monthCharges" description:"Charges in PLN for each month derived from the charge records, January first, as twelve decimal strings." required:"true"`
	CreatedAt                isotime.Time          `json:"createdAt" description:"Creation date-time of the record in UTC (ISO 8601 with milliseconds); never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
	UpdatedAt                isotime.Time          `json:"updatedAt" description:"Date-time (UTC ISO 8601) of the last change to the record; never null." example:"2025-01-15T10:30:00.000Z" required:"true"`
}

// ToPdfDto maps a payment for the pages and the PDF.
func ToPdfDto(payment Payment) Dto {
	return Dto{
		ID:                       payment.ID,
		ApartmentID:              payment.ApartmentID,
		Year:                     payment.Year,
		DateFrom:                 isotime.Time(payment.DateFrom),
		DateTo:                   isotime.Time(payment.DateTo),
		OpeningBalance:           payment.OpeningBalance,
		CalculatedClosingBalance: payment.CalculatedClosingBalance,
		OpeningDebt:              payment.OpeningDebt,
		OpeningSurplus:           payment.OpeningSurplus,
		Payments:                 payment.Payments,
		CalculatedCharges:        payment.CalculatedCharges,
		CreatedAt:                isotime.Time(payment.CreatedAt),
		UpdatedAt:                isotime.Time(payment.UpdatedAt),
	}
}
