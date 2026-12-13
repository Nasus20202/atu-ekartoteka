package payments

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

// paymentJSON is a payment as the generator wrote it: one field per month.

func TestDtoAmounts(t *testing.T) {
	t.Parallel()
	payment := Payment{
		OpeningBalance: dec.MustParse("1.2300"), CalculatedClosingBalance: dec.MustParse("-4.5600"), OpeningSurplus: dec.MustParse("7.8900"),
		DateFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	payment.Payments[0] = dec.MustParse("10.0000")
	payment.CalculatedCharges[0] = dec.MustParse("2.5000")
	encoded, _ := json.Marshal(ToPdfDto(payment))
	var fields map[string]any
	_ = json.Unmarshal(encoded, &fields)
	want := map[string]any{
		"openingBalance": "1.23", "calculatedClosingBalance": "-4.56", "openingSurplus": "7.89", "januaryPayments": "10",
		"calculatedJanuaryCharges": "2.5", "dateFrom": "2024-01-01T00:00:00.000Z", "decemberPayments": "0", "openingDebt": "0",
	}
	for key, value := range want {
		assert.Equal(t, value, fields[key], "%s = %v, want %v", key, fields[key], value)
	}
	assert.Equal(t, 11+2*sharedpayments.MonthsInYear, len(fields), "%d fields", len(fields))
}

func TestParsePaymentYear(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]int{"2025": 2025, "1900": 1900, "2100": 2100, "\t2025": 2025, "+2025": 2025} {
		got, ok := ParsePaymentYear(text)
		assert.True(t, ok, "%q = %d %v", text, got, ok)
		assert.Equal(t, want, got, "%q = %d %v", text, got, ok)
	}
	for _, text := range []string{"abc", "1899", "2101", "", "-2025", "0x7e9", "2025abc"} {
		got, ok := ParsePaymentYear(text)
		assert.False(t, ok, "%q should be rejected, got %d", text, got)
	}
}
