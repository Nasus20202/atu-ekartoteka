package payments

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func TestDerivePaymentAndPayments(t *testing.T) {
	t.Parallel()
	when := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	var months sharedpayments.Months
	for i := range months {
		months[i] = decimal.RequireFromString("10.00")
	}
	payment := Payment{
		ID: "p1", ApartmentID: "a1", Year: 2025, DateFrom: when, DateTo: when.AddDate(0, 11, 0),
		OpeningBalance: decimal.RequireFromString("100.00"), Payments: months,
	}
	sums := ChargeSumsByPeriod{"202501": decimal.RequireFromString("50.00")}
	derived := DerivePayment(payment, sums, "202512")
	assert.Equal(t, "50", derived.CalculatedCharges[0].String(), "january charges = %s", derived.CalculatedCharges[0])
	assert.Equal(t, "170", derived.CalculatedClosingBalance.String(), "closing = %s, want 100 opening + 120 payments - 50 charges", derived.CalculatedClosingBalance)

	all := DerivePayments([]Payment{payment, {ID: "p2", ApartmentID: "a2", Year: 2025, DateFrom: when, DateTo: when}},
		MonthlyChargeSums{"a1": sums}, "202512")
	assert.Equal(t, 2, len(all), "derived = %+v", all)
	assert.Equal(t, "50", all[0].CalculatedCharges[0].String(), "derived = %+v", all)
	assert.Equal(t, "0", all[1].CalculatedCharges[0].String(), "derived = %+v", all)
	got := DerivePayments(nil, nil, "202512")
	assert.Equal(t, 0, len(got), "empty = %+v", got)
}
