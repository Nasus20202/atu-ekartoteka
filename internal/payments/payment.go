// Package payments holds the payment models and their DTOs.
package payments

import (
	"time"

	"github.com/shopspring/decimal"

	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

// MonthKeys are the JSON names of the monthly payment fields, January first.
var MonthKeys = [sharedpayments.MonthsInYear]string{
	"januaryPayments", "februaryPayments", "marchPayments", "aprilPayments", "mayPayments", "junePayments",
	"julyPayments", "augustPayments", "septemberPayments", "octoberPayments", "novemberPayments", "decemberPayments",
}

// CalculatedChargeKeys are the JSON names of the monthly charges derived from charge records.
var CalculatedChargeKeys = [sharedpayments.MonthsInYear]string{
	"calculatedJanuaryCharges", "calculatedFebruaryCharges", "calculatedMarchCharges", "calculatedAprilCharges",
	"calculatedMayCharges", "calculatedJuneCharges", "calculatedJulyCharges", "calculatedAugustCharges",
	"calculatedSeptemberCharges", "calculatedOctoberCharges", "calculatedNovemberCharges", "calculatedDecemberCharges",
}

// Payment is a yearly payment record as presented: the monthly charges and the closing
// balance are derived from charge records, the incorrect values loaded from the files
// (the legacy fields) are not part of it.
type Payment struct {
	ID          string
	ApartmentID string
	Year        int
	DateFrom    time.Time
	DateTo      time.Time

	OpeningBalance decimal.Decimal
	// CalculatedClosingBalance is derived from charge records.
	CalculatedClosingBalance decimal.Decimal
	OpeningDebt              decimal.Decimal
	OpeningSurplus           decimal.Decimal

	Payments sharedpayments.Months
	// CalculatedCharges are the monthly charges derived from charge records.
	CalculatedCharges sharedpayments.Months

	CreatedAt time.Time
	UpdatedAt time.Time
}

// ChargeSumsByPeriod is the sum of an apartment's charges per "YYYYMM" period.
type ChargeSumsByPeriod map[string]decimal.Decimal

// MonthlyChargeSums is ChargeSumsByPeriod of each apartment, by apartment id.
type MonthlyChargeSums map[string]ChargeSumsByPeriod
