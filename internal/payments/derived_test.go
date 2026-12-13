package payments

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func TestDerivePaymentAndPayments(t *testing.T) {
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
	if derived.CalculatedCharges[0].String() != "50" {
		t.Errorf("january charges = %s", derived.CalculatedCharges[0])
	}
	if derived.CalculatedClosingBalance.String() != "170" {
		t.Errorf("closing = %s, want 100 opening + 120 payments - 50 charges", derived.CalculatedClosingBalance)
	}

	all := DerivePayments([]Payment{payment, {ID: "p2", ApartmentID: "a2", Year: 2025, DateFrom: when, DateTo: when}},
		MonthlyChargeSums{"a1": sums}, "202512")
	if len(all) != 2 || all[0].CalculatedCharges[0].String() != "50" || all[1].CalculatedCharges[0].String() != "0" {
		t.Errorf("derived = %+v", all)
	}
	if got := DerivePayments(nil, nil, "202512"); len(got) != 0 {
		t.Errorf("empty = %+v", got)
	}
}
