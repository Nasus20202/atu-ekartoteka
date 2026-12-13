package parse

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func parseWplaty(t *testing.T, text string) []PaymentEntry {
	t.Helper()
	entries, err := Payments(encode(t, text))
	require.NoError(t, err)
	return entries
}

func TestParsePayments(t *testing.T) {
	t.Parallel()
	entries := parseWplaty(t, "W00162#hoa1-hoa1-00000-00001M#2025#01/01/2025#30/11/2025#0#20#0#0#318#620#318#0#318#0#318#0#318#638#318#0#318#0#318#636#318#636#318#0#318#0#0#0#-948,00\n"+
		"W00163#hoa1-hoa1-00000-00002M#2025#01/01/2025#30/11/2025#0#300#0#0#318#310#318#310#318#318#318#318#318#318#318#318#318#0#318#0#318#318#318#318#318#0#0#0#-670,00")
	require.Equal(t, 2, len(entries), "entries: %d", len(entries))
	e := entries[0]
	assert.Equal(t, "W00162", e.ExternalID, "entry: %+v", e)
	assert.Equal(t, "hoa1-hoa1-00000-00001M", e.ApartmentCode, "entry: %+v", e)
	assert.Equal(t, 2025, e.Year, "entry: %+v", e)
	assert.Equal(t, "20", decimalText(e.OpeningBalance), "entry: %+v", e)
	assert.Equal(t, "3498", decimalText(e.TotalCharges), "entry: %+v", e)
	assert.Equal(t, "-948", decimalText(e.ClosingBalance), "entry: %+v", e)
	assert.Equal(t, 12, len(e.MonthlyPayments), "entry: %+v", e)
	assert.Equal(t, "620", decimalText(e.MonthlyPayments[0]), "entry: %+v", e)
	assert.Equal(t, "0", decimalText(e.MonthlyPayments[1]), "entry: %+v", e)
	assert.Equal(t, "0", decimalText(e.MonthlyPayments[2]), "entry: %+v", e)
	assert.Equal(t, 12, len(e.MonthlyCharges), "entry: %+v", e)
	assert.Equal(t, "318", decimalText(e.MonthlyCharges[0]), "entry: %+v", e)
	assert.Equal(t, "318", decimalText(e.MonthlyCharges[1]), "entry: %+v", e)
	got := parseWplaty(t, "")
	assert.Equal(t, 0, len(got), "empty: %+v", got)
}

func TestParsePaymentsDates(t *testing.T) {
	t.Parallel()
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	require.NoError(t, err)
	e := parseWplaty(t, "W00162#hoa1-hoa1-00000-00001M#2025#01/01/2025#31/12/2025#100,50#200,75#0#0#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#0#0#-1180,00")[0]
	assert.NotNil(t, e.DateFrom, "dates: %v %v", e.DateFrom, e.DateTo)
	assert.NotNil(t, e.DateTo, "dates: %v %v", e.DateFrom, e.DateTo)
	assert.True(t, time.Time(*e.DateFrom).Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, warsaw)), "dates: %v %v", e.DateFrom, e.DateTo)
	assert.True(t, time.Time(*e.DateTo).Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, warsaw)), "dates: %v %v", e.DateFrom, e.DateTo)
}

func TestParsePaymentsCommaDecimals(t *testing.T) {
	t.Parallel()
	parts := []string{"W00162", "hoa1-hoa1-00000-00001M", "2025", "01/01/2025", "31/12/2025", "100,50", "200,75", "0", "0"}
	for range 12 {
		parts = append(parts, "50,25", "50,25")
	}
	parts = append(parts, "-250,50")
	e := parseWplaty(t, strings.Join(parts, "#"))[0]
	assert.Equal(t, "100.25", decimalText(e.OpeningBalance), "entry: %+v", e)
	assert.Equal(t, "603", decimalText(e.TotalCharges), "entry: %+v", e)
	assert.Equal(t, "-250.5", decimalText(e.ClosingBalance), "entry: %+v", e)
	assert.Equal(t, "50.25", decimalText(e.MonthlyPayments[0]), "entry: %+v", e)
	assert.Equal(t, "50.25", decimalText(e.MonthlyCharges[0]), "entry: %+v", e)
}

func TestParsePaymentsEmptyMonthsAndInvalidLines(t *testing.T) {
	t.Parallel()
	months := strings.Repeat("#", 23)
	text := strings.Join([]string{
		"no separators",
		"W3#APT#too#few#fields",
		"W1#APT#2025#01/01/2025#31/12/2025#0#0#0#0#" + months + "#10,00",
	}, "\n")
	entries := parseWplaty(t, text)
	assert.Equal(t, 1, len(entries), "entries: %+v", entries)
	assert.Equal(t, "0", decimalText(entries[0].TotalCharges), "entries: %+v", entries)
	assert.Equal(t, "10", decimalText(entries[0].ClosingBalance), "entries: %+v", entries)
	badYear := "W2#APT#abcd#01/01/2025#31/12/2025#0#0#0#0#" + months + "#10,00"
	_, err := Payments(encode(t, badYear))
	assert.NotNil(t, err, "unreadable payment year accepted")
	zeros := strings.TrimSuffix(strings.Repeat("0#", 24), "#")
	text = "W1#APT1#2025#01/01/2025#31/12/2025#0#0#0#0#" + zeros + "#10,00\rW2#APT2#2025#01/01/2025#31/12/2025#0#0#0#0#" + zeros + "#20,00"
	got := parseWplaty(t, text)
	assert.Equal(t, 2, len(got), "CR-only: %d", len(got))
}

func TestParsePaymentsUnreadableAmountFailsTheFile(t *testing.T) {
	t.Parallel()
	zeros := strings.TrimSuffix(strings.Repeat("0#", 24), "#")
	_, err := Payments([]byte("W1#APT#2025#01/01/2025#31/12/2025#0#x#0#0#" + zeros + "#0"))
	assert.NotNil(t, err, "err: %v", err)
	assert.Equal(t, "[DecimalError] Invalid argument: x", err.Error(), "err: %v", err)
}
