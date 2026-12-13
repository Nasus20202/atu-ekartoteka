package payments

import sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"

// DerivePayment replaces the calculated monthly charges and the closing
// balance of a payment with figures derived from charge records, zero after
// maxPeriod, as applyDerivedFigures did.
func DerivePayment(payment Payment, chargeSums ChargeSumsByPeriod, maxPeriod string) Payment {
	figures := sharedpayments.ComputeFigures(
		payment.Year, payment.OpeningBalance, payment.Payments, chargeSums, maxPeriod,
	)
	payment.CalculatedCharges = figures.MonthlyCharges
	payment.CalculatedClosingBalance = figures.ClosingBalance
	return payment
}

// DerivePayments derives every payment of the apartments from one map of
// monthly charge sums, keyed by apartment id.
func DerivePayments(list []Payment, sums MonthlyChargeSums, maxPeriod string) []Payment {
	derived := make([]Payment, len(list))
	for i, payment := range list {
		derived[i] = DerivePayment(payment, sums[payment.ApartmentID], maxPeriod)
	}
	return derived
}
