package dashboard

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/charges"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
)

// PeriodTotalDto is the number of charge lines of a period and their total.
type PeriodTotalDto struct {
	_      struct{}        `description:"Aggregate of charges in one period: the period (YYYYMM), the number of charges and their total in PLN."`
	Period string          `json:"period" description:"Accounting period in YYYYMM format (Europe/Warsaw), for example '202501' for January 2025." example:"202501" required:"true"`
	Count  int             `json:"count" description:"Number of records in the group; a count, never negative." example:"3" required:"true"`
	Total  decimal.Decimal `json:"total" description:"Sum of charges in the period in PLN as a decimal string; positive means charged to the caller's apartments." example:"150.40" required:"true"`
}

// ChargeTotalsDto holds the totals of the current and previous period.
type ChargeTotalsDto struct {
	_        struct{}       `description:"Charge totals of the caller's apartments for the current and the previous period, in PLN."`
	Current  PeriodTotalDto `json:"current" description:"Totals for the current period; see PeriodTotal." required:"true"`
	Previous PeriodTotalDto `json:"previous" description:"Totals for the previous period; see PeriodTotal." required:"true"`
}

// MonthlyChargeDto is the summed charges of one apartment in one period.
type MonthlyChargeDto struct {
	_           struct{}        `description:"Charges of one month in PLN as a decimal string, with the period in YYYYMM format."`
	Period      string          `json:"period" description:"Accounting period in YYYYMM format (Europe/Warsaw), for example '202501' for January 2025." example:"202501" required:"true"`
	TotalAmount decimal.Decimal `json:"totalAmount" description:"Sum of the caller's charges in this month in PLN as a decimal string; positive means charged." example:"1250.00" required:"true"`
}

// MonthlyChargesDto is the monthly charge sums of one apartment.
type MonthlyChargesDto struct {
	_           struct{}           `description:"Monthly charge sums ending at the current month for one apartment, for the dashboard chart."`
	ApartmentID string             `json:"apartmentId" description:"cuid2 identifier of the apartment this record belongs to; always the caller's own apartment on tenant endpoints." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Charges     []MonthlyChargeDto `json:"charges" description:"Charges of the apartment grouped by period (YYYYMM), oldest first; empty when the apartment has no charges." required:"true"`
}

// ChargesApartmentDto is an apartment with its charges in the history window
// and its full association.
type ChargesApartmentDto struct {
	_ struct{} `description:"One apartment of the charges overview (or payment overview) with its association and its charge periods."`
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto              `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
	Charges               []charges.PeriodItemDto `json:"charges" description:"Charges of the apartment grouped by period (YYYYMM), oldest first; empty when the apartment has no charges." required:"true"`
}

// ChargesOverviewDto is the charges overview of all the user's apartments.
type ChargesOverviewDto struct {
	_          struct{}              `description:"Charge summary per apartment of the caller: the caller's apartments that have charges, each with its association and charge periods."`
	Apartments []ChargesApartmentDto `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
}

// ApartmentChargesDto is one apartment with its charges in the window; the
// apartment fields are flattened.
type ApartmentChargesDto struct {
	_ struct{} `description:"Charges of one apartment of the caller grouped by period, with the apartment's association."`
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto              `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
	Charges               []charges.PeriodItemDto `json:"charges" description:"Charges of the apartment grouped by period (YYYYMM), oldest first; empty when the apartment has no charges." required:"true"`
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
