package payments

import (
	"encoding/json"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

// Dto is a payment as the browser receives it; amounts are decimal strings.
type Dto struct {
	ID                       string
	ApartmentID              string
	Year                     int
	DateFrom                 isotime.Time
	DateTo                   isotime.Time
	OpeningBalance           decimal.Decimal
	CalculatedClosingBalance decimal.Decimal
	OpeningDebt              decimal.Decimal
	OpeningSurplus           decimal.Decimal
	Payments                 sharedpayments.Months
	CalculatedCharges        sharedpayments.Months
	CreatedAt                isotime.Time
	UpdatedAt                isotime.Time
}

// MarshalJSON writes the flat object the components read: one field per month.
func (d Dto) MarshalJSON() ([]byte, error) {
	fields := map[string]any{
		"id":                       d.ID,
		"apartmentId":              d.ApartmentID,
		"year":                     d.Year,
		"dateFrom":                 d.DateFrom,
		"dateTo":                   d.DateTo,
		"openingBalance":           d.OpeningBalance,
		"calculatedClosingBalance": d.CalculatedClosingBalance,
		"openingDebt":              d.OpeningDebt,
		"openingSurplus":           d.OpeningSurplus,
		"createdAt":                d.CreatedAt,
		"updatedAt":                d.UpdatedAt,
	}
	for index := range sharedpayments.MonthsInYear {
		fields[MonthKeys[index]] = d.Payments[index]
		fields[CalculatedChargeKeys[index]] = d.CalculatedCharges[index]
	}
	return json.Marshal(fields)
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
