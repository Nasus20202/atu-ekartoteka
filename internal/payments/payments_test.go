package payments

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func TestDtoAmounts(t *testing.T) {
	t.Parallel()
	payment := Payment{
		OpeningBalance: dec.MustParse("1.2300"), CalculatedClosingBalance: dec.MustParse("-4.5600"), OpeningSurplus: dec.MustParse("7.8900"),
		DateFrom: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	payment.Payments[0] = dec.MustParse("10.0000")
	payment.CalculatedCharges[sharedpayments.MonthsInYear-1] = dec.MustParse("2.5000")
	encoded, err := json.Marshal(ToPdfDto(payment))
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(encoded, &fields))

	assert.Equal(t, "1.23", fields["openingBalance"])
	assert.Equal(t, "-4.56", fields["closingBalance"])
	assert.Equal(t, "7.89", fields["openingSurplus"])
	assert.Equal(t, "2024-01-01T00:00:00.000Z", fields["dateFrom"])

	monthPayments, ok := fields["monthPayments"].([]any)
	require.True(t, ok, "monthPayments is %T, want an array", fields["monthPayments"])
	require.Len(t, monthPayments, sharedpayments.MonthsInYear)
	assert.Equal(t, "10", monthPayments[0])
	assert.Equal(t, "0", monthPayments[sharedpayments.MonthsInYear-1])

	monthCharges, ok := fields["monthCharges"].([]any)
	require.True(t, ok, "monthCharges is %T, want an array", fields["monthCharges"])
	require.Len(t, monthCharges, sharedpayments.MonthsInYear)
	assert.Equal(t, "2.5", monthCharges[sharedpayments.MonthsInYear-1])
}

func TestDtoOmitsLegacyFileFields(t *testing.T) {
	t.Parallel()
	encoded, err := json.Marshal(ToPdfDto(Payment{}))
	require.NoError(t, err)
	var fields map[string]any
	require.NoError(t, json.Unmarshal(encoded, &fields))
	for _, key := range []string{"calculatedClosingBalance", "januaryPayments", "decemberPayments", "calculatedJanuaryCharges"} {
		assert.NotContains(t, fields, key)
	}
	assert.Len(t, fields, 13, "%v", fields)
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
