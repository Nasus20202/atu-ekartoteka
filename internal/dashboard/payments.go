package dashboard

import (
	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/payments"
)

// PaymentsApartmentDto is an apartment with its derived payments and its
// full association.
type PaymentsApartmentDto struct {
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto     `json:"homeownersAssociation"`
	Payments              []payments.Dto `json:"payments"`
}

// PaymentsOverviewDto is the payments overview of all the user's apartments.
type PaymentsOverviewDto struct {
	Apartments []PaymentsApartmentDto `json:"apartments"`
}

// PaymentApartmentDto is the apartment of a payment detail.
type PaymentApartmentDto struct {
	apartments.SummaryDto
	HomeownersAssociation HoaFullDto `json:"homeownersAssociation"`
}

// PaymentDetailsDto is one payment year of an apartment.
type PaymentDetailsDto struct {
	Apartment    PaymentApartmentDto `json:"apartment"`
	Payment      payments.Dto        `json:"payment"`
	PaymentYears []int               `json:"paymentYears"`
	CutoffPeriod string              `json:"cutoffPeriod"`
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
