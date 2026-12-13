package dashboard

import (
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
)

// PaymentsApartmentDto is an apartment with its derived payments and its
// full association.
type PaymentsApartmentDto struct {
	_ struct{} `description:"One apartment of the payments overview with its association and payment years."`
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto     `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
	Payments              []payments.Dto `json:"payments" description:"Payments of the apartment, oldest first; empty when the apartment has no payments." required:"true"`
}

// PaymentsOverviewDto is the payments overview of all the user's apartments.
type PaymentsOverviewDto struct {
	_          struct{}               `description:"Payment years and closing balances per apartment of the caller; amounts in PLN as decimal strings."`
	Apartments []PaymentsApartmentDto `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
}

// PaymentApartmentDto is the apartment of a payment detail.
type PaymentApartmentDto struct {
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto `json:"homeownersAssociation" description:"The homeowners' association of the apartment; see the association schema for its fields." required:"true"`
}

// PaymentDetailsDto is one payment year of an apartment.
type PaymentDetailsDto struct {
	_            struct{}            `description:"Monthly charges and payments of one apartment for one year, with opening and closing balances in PLN."`
	Apartment    PaymentApartmentDto `json:"apartment" required:"true" description:"The apartment the payment details belong to, with its association."`
	Payment      payments.Dto        `json:"payment" description:"Payment summary of the apartment for the selected year; amounts in PLN as decimal strings, positive balances are owed by the tenant." required:"true"`
	PaymentYears []int               `json:"paymentYears" description:"Years (for example 2025) for which payments exist for the apartment, newest first; empty when there are none." required:"true"`
	CutoffPeriod string              `json:"cutoffPeriod" description:"Last period (YYYYMM, Europe/Warsaw) included in the stored data; charges after it are not shown." example:"202412" required:"true"`
}

// ToPaymentDtos maps payments to their DTOs.
func ToPaymentDtos(list []payments.Payment) []payments.Dto {
	dtos := make([]payments.Dto, len(list))
	for i, payment := range list {
		dtos[i] = payments.ToPdfDto(payment)
	}
	return dtos
}

// ToPaymentsApartmentDto maps one apartment of the payments overview.
func ToPaymentsApartmentDto(
	apartment apartments.Apartment,
	association hoa.HomeownersAssociation,
	list []payments.Payment,
) PaymentsApartmentDto {
	return PaymentsApartmentDto{
		SummaryDto:            apartments.ToSummaryDto(apartment),
		HomeownersAssociation: ToHoaFullDto(association),
		Payments:              ToPaymentDtos(list),
	}
}

// ToPaymentApartmentDto maps the apartment of a payment detail.
func ToPaymentApartmentDto(apartment apartments.Apartment, association hoa.HomeownersAssociation) PaymentApartmentDto {
	return PaymentApartmentDto{
		SummaryDto:            apartments.ToSummaryDto(apartment),
		HomeownersAssociation: ToHoaFullDto(association),
	}
}
