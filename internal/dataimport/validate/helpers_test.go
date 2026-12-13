package validate

import (
	"fmt"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

func d(value any) decimal.Decimal {
	return dataimport.MustDecimal(fmt.Sprint(value))
}

func months(values ...any) []decimal.Decimal {
	result := make([]decimal.Decimal, monthsInYear)
	for i := range result {
		result[i] = decimal.Zero
	}
	for i, value := range values {
		result[i] = d(value)
	}
	return result
}

func nal(owner, apartment, period string, total any) parse.ChargeEntry {
	return parse.ChargeEntry{
		ID: owner, ApartmentExternalID: apartment, Period: period, LineNo: 1, Description: "Czynsz",
		Quantity: d(1), Unit: "szt", UnitPrice: d(total), TotalAmount: d(total),
		DateFrom: isotimePtr(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)),
	}
}

func payment(owner, apartment string, year int, charges []decimal.Decimal) parse.PaymentEntry {
	return parse.PaymentEntry{
		ExternalID: owner, ApartmentCode: apartment, Year: year,
		OpeningDebt: d(0), OpeningSurplus: d(0), OpeningBalance: d(0), TotalCharges: dataimport.SumDecimals(charges),
		MonthlyCharges: charges, MonthlyPayments: months(), ClosingBalance: d(0),
	}
}

func isotimePtr(v time.Time) *isotime.Time {
	converted := isotime.Time(v)
	return &converted
}

func intPtr(v int) *int { return &v }

func strPtr(v string) *string { return &v }

func deref(value *string) string {
	if value == nil {
		return "<nil>"
	}
	return *value
}

func requireLen[T any](t *testing.T, label string, items []T, want int) {
	t.Helper()
	if len(items) != want {
		t.Fatalf("%s: %d items, want %d: %+v", label, len(items), want, items)
	}
}
