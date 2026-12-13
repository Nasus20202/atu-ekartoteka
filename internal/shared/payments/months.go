// Package payments ports the yearly payment figures: non-empty months, totals
// and the balances derived from charge records.
package payments

import (
	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
)

// MonthsInYear is the number of monthly figures in a payment record.
const MonthsInYear = 12

// Months holds one figure per month, January first.
type Months [MonthsInYear]decimal.Decimal

// NonEmptyMonth is a month with a payment or a charge.
type NonEmptyMonth struct {
	MonthIndex int
	Charges    decimal.Decimal
	Payments   decimal.Decimal
}

// NonEmptyMonths lists the months with a payment or a charge, in order.
// A payment without a year passes 0. An empty maxPeriod keeps every month.
func NonEmptyMonths(year int, payments, charges Months, maxPeriod string) []NonEmptyMonth {
	months := []NonEmptyMonth{}
	for monthIndex := range MonthsInYear {
		if payments[monthIndex].IsZero() && charges[monthIndex].IsZero() {
			continue
		}
		if maxPeriod != "" && period.FromMonthIndex(year, monthIndex) > maxPeriod {
			continue
		}
		months = append(months, NonEmptyMonth{
			MonthIndex: monthIndex,
			Charges:    charges[monthIndex],
			Payments:   payments[monthIndex],
		})
	}
	return months
}

// Totals are the sums of a payment year, without and with the opening figures.
type Totals struct {
	YearPayments  decimal.Decimal
	YearCharges   decimal.Decimal
	TotalPayments decimal.Decimal
	TotalCharges  decimal.Decimal
}

// PaymentTotals adds the opening surplus to payments and the debt to charges.
func PaymentTotals(payments, charges Months, openingSurplus, openingDebt decimal.Decimal) Totals {
	yearPayments := dec.Sum(payments[:]...)
	yearCharges := dec.Sum(charges[:]...)
	return Totals{
		YearPayments:  yearPayments,
		YearCharges:   yearCharges,
		TotalPayments: yearPayments.Add(openingSurplus),
		TotalCharges:  yearCharges.Add(openingDebt),
	}
}

// Figures are the monthly charges and balances derived from charge records.
type Figures struct {
	MonthlyCharges  Months
	MonthlyBalances Months
	ClosingBalance  decimal.Decimal
}

// ComputeFigures takes monthly charges from charge sums by period (zero after
// maxPeriod); the running and closing balance start from the opening balance.
// The derived figures replace the legacy values imported from wplaty.txt.
func ComputeFigures(
	year int,
	openingBalance decimal.Decimal,
	payments Months,
	chargeSums map[string]decimal.Decimal,
	maxPeriod string,
) Figures {
	var figures Figures
	for monthIndex := range MonthsInYear {
		monthPeriod := period.FromMonthIndex(year, monthIndex)
		if monthPeriod <= maxPeriod {
			figures.MonthlyCharges[monthIndex] = chargeSums[monthPeriod]
		}
	}

	balance := openingBalance
	for monthIndex := range MonthsInYear {
		balance = balance.Add(payments[monthIndex]).Sub(figures.MonthlyCharges[monthIndex])
		figures.MonthlyBalances[monthIndex] = balance
	}

	figures.ClosingBalance = openingBalance.
		Add(dec.Sum(payments[:]...)).
		Sub(dec.Sum(figures.MonthlyCharges[:]...))
	return figures
}
