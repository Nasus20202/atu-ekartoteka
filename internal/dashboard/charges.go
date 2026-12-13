package dashboard

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
)

// PeriodTotalDto is the number of charge lines of a period and their total.
type PeriodTotalDto struct {
	Period string          `json:"period"`
	Count  int             `json:"count"`
	Total  decimal.Decimal `json:"total"`
}

// ChargeTotalsDto holds the totals of the current and previous period.
type ChargeTotalsDto struct {
	Current  PeriodTotalDto `json:"current"`
	Previous PeriodTotalDto `json:"previous"`
}

// MonthlyChargeDto is the summed charges of one apartment in one period.
type MonthlyChargeDto struct {
	Period      string          `json:"period"`
	TotalAmount decimal.Decimal `json:"totalAmount"`
}

// MonthlyChargesDto is the monthly charge sums of one apartment.
type MonthlyChargesDto struct {
	ApartmentID string             `json:"apartmentId"`
	Charges     []MonthlyChargeDto `json:"charges"`
}

// ChargesApartmentDto is an apartment with its charges in the history window
// and its full association.
type ChargesApartmentDto struct {
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto              `json:"homeownersAssociation"`
	Charges               []charges.PeriodItemDto `json:"charges"`
}

// ChargesOverviewDto is the charges overview of all the user's apartments.
type ChargesOverviewDto struct {
	Apartments []ChargesApartmentDto `json:"apartments"`
}

// ApartmentChargesDto is one apartment with its charges in the window; the
// apartment fields are flattened.
type ApartmentChargesDto struct {
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto              `json:"homeownersAssociation"`
	Charges               []charges.PeriodItemDto `json:"charges"`
}

// ToPeriodItemDtos maps charges to period items.
func ToPeriodItemDtos(list []charges.Charge) []charges.PeriodItemDto {
	items := make([]charges.PeriodItemDto, len(list))
	for i, charge := range list {
		items[i] = charges.ToPeriodItemDto(charge)
	}
	return items
}

// ToChargesApartmentDto maps one apartment of the charges overview.
func ToChargesApartmentDto(
	apartment apartments.Apartment,
	association hoa.HomeownersAssociation,
	list []charges.Charge,
) ChargesApartmentDto {
	return ChargesApartmentDto{
		SummaryDto:            apartments.ToSummaryDto(apartment),
		HomeownersAssociation: ToHoaFullDto(association),
		Charges:               ToPeriodItemDtos(list),
	}
}

// ToApartmentChargesDto maps the charges detail of one apartment.
func ToApartmentChargesDto(
	apartment apartments.Apartment,
	association hoa.HomeownersAssociation,
	list []charges.Charge,
) ApartmentChargesDto {
	return ApartmentChargesDto{
		SummaryDto:            apartments.ToSummaryDto(apartment),
		HomeownersAssociation: ToHoaFullDto(association),
		Charges:               ToPeriodItemDtos(list),
	}
}
