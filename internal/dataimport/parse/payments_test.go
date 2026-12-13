package parse

import (
	"strings"
	"testing"
	"time"
)

func parseWplaty(t *testing.T, text string) []PaymentEntry {
	t.Helper()
	entries, err := Payments(encode(t, text))
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func TestParsePayments(t *testing.T) {
	entries := parseWplaty(t, "W00162#hoa1-hoa1-00000-00001M#2025#01/01/2025#30/11/2025#0#20#0#0#318#620#318#0#318#0#318#0#318#638#318#0#318#0#318#636#318#636#318#0#318#0#0#0#-948,00\n"+
		"W00163#hoa1-hoa1-00000-00002M#2025#01/01/2025#30/11/2025#0#300#0#0#318#310#318#310#318#318#318#318#318#318#318#318#318#0#318#0#318#318#318#318#318#0#0#0#-670,00")
	if len(entries) != 2 {
		t.Fatalf("entries: %d", len(entries))
	}
	e := entries[0]
	if e.ExternalID != "W00162" || e.ApartmentCode != "hoa1-hoa1-00000-00001M" || e.Year != 2025 ||
		decimalText(e.OpeningBalance) != "20" || decimalText(e.TotalCharges) != "3498" || decimalText(e.ClosingBalance) != "-948" ||
		len(e.MonthlyPayments) != 12 || decimalText(e.MonthlyPayments[0]) != "620" || decimalText(e.MonthlyPayments[1]) != "0" ||
		decimalText(e.MonthlyPayments[2]) != "0" || len(e.MonthlyCharges) != 12 || decimalText(e.MonthlyCharges[0]) != "318" ||
		decimalText(e.MonthlyCharges[1]) != "318" {
		t.Errorf("entry: %+v", e)
	}
	if got := parseWplaty(t, ""); len(got) != 0 {
		t.Errorf("empty: %+v", got)
	}
}

func TestParsePaymentsDates(t *testing.T) {
	warsaw, err := time.LoadLocation("Europe/Warsaw")
	if err != nil {
		t.Fatal(err)
	}
	e := parseWplaty(t, "W00162#hoa1-hoa1-00000-00001M#2025#01/01/2025#31/12/2025#100,50#200,75#0#0#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#100#0#0#-1180,00")[0]
	if e.DateFrom == nil || e.DateTo == nil || !time.Time(*e.DateFrom).Equal(time.Date(2025, 1, 1, 0, 0, 0, 0, warsaw)) || !time.Time(*e.DateTo).Equal(time.Date(2025, 12, 31, 0, 0, 0, 0, warsaw)) {
		t.Errorf("dates: %v %v", e.DateFrom, e.DateTo)
	}
}

func TestParsePaymentsCommaDecimals(t *testing.T) {
	parts := []string{"W00162", "hoa1-hoa1-00000-00001M", "2025", "01/01/2025", "31/12/2025", "100,50", "200,75", "0", "0"}
	for range 12 {
		parts = append(parts, "50,25", "50,25")
	}
	parts = append(parts, "-250,50")
	e := parseWplaty(t, strings.Join(parts, "#"))[0]
	if decimalText(e.OpeningBalance) != "100.25" || decimalText(e.TotalCharges) != "603" || decimalText(e.ClosingBalance) != "-250.5" ||
		decimalText(e.MonthlyPayments[0]) != "50.25" || decimalText(e.MonthlyCharges[0]) != "50.25" {
		t.Errorf("entry: %+v", e)
	}
}

func TestParsePaymentsEmptyMonthsAndInvalidLines(t *testing.T) {
	months := strings.Repeat("#", 23)
	text := strings.Join([]string{
		"no separators",
		"W3#APT#too#few#fields",
		"W1#APT#2025#01/01/2025#31/12/2025#0#0#0#0#" + months + "#10,00",
	}, "\n")
	entries := parseWplaty(t, text)
	if len(entries) != 1 || decimalText(entries[0].TotalCharges) != "0" || decimalText(entries[0].ClosingBalance) != "10" {
		t.Errorf("entries: %+v", entries)
	}
	badYear := "W2#APT#abcd#01/01/2025#31/12/2025#0#0#0#0#" + months + "#10,00"
	if _, err := Payments(encode(t, badYear)); err == nil {
		t.Error("unreadable payment year accepted")
	}
	zeros := strings.TrimSuffix(strings.Repeat("0#", 24), "#")
	text = "W1#APT1#2025#01/01/2025#31/12/2025#0#0#0#0#" + zeros + "#10,00\rW2#APT2#2025#01/01/2025#31/12/2025#0#0#0#0#" + zeros + "#20,00"
	if got := parseWplaty(t, text); len(got) != 2 {
		t.Errorf("CR-only: %d", len(got))
	}
}

func TestParsePaymentsUnreadableAmountFailsTheFile(t *testing.T) {
	zeros := strings.TrimSuffix(strings.Repeat("0#", 24), "#")
	_, err := Payments([]byte("W1#APT#2025#01/01/2025#31/12/2025#0#x#0#0#" + zeros + "#0"))
	if err == nil || err.Error() != "[DecimalError] Invalid argument: x" {
		t.Errorf("err: %v", err)
	}
}
