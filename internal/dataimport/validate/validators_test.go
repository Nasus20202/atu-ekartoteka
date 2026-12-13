package validate

import (
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

func line(id string, quantity, unitPrice, total any) parse.ChargeEntry {
	entry := nal(id, "APT001", "2024-01", total)
	entry.Quantity, entry.UnitPrice, entry.Unit = d(quantity), d(unitPrice), "m2"
	return entry
}

func TestNalCzynsz(t *testing.T) {
	cases := []struct {
		name    string
		entries []parse.ChargeEntry
		want    int
	}{
		{"valid", []parse.ChargeEntry{line("NAL001", 10, 5.5, 55.0), line("NAL001", 1, 100, 100)}, 0},
		{"within tolerance", []parse.ChargeEntry{line("NAL001", 10, 5.5, 55.009)}, 0},
		{"above tolerance", []parse.ChargeEntry{line("NAL001", 10, 5.5, 55.02)}, 1},
		{"several", []parse.ChargeEntry{line("NAL001", 10, 5.5, 60.0), line("NAL002", 2, 3.0, 10.0)}, 2},
		{"empty", nil, 0},
	}
	for _, c := range cases {
		requireLen(t, c.name, NalCzynsz(c.entries), c.want)
	}

	warnings := NalCzynsz([]parse.ChargeEntry{line("NAL001", 10, 5.5, 60.0)})
	w := warnings[0]
	if !strings.Contains(w.Message, "NAL001") || !strings.Contains(w.Message, "60") || w.ApartmentExternalID != "APT001" ||
		deref(w.Period) != "2024-01" || *w.LineNo != 1 || deref(w.Difference) != "5.0000" {
		t.Errorf("warning: %+v", w)
	}
	want := "Naliczenie NAL001 (lokal APT001, linia 1): suma 60.0000 ≠ 10.0000 × 5.5000 = 55.0000 (różnica 5.0000)"
	if w.Message != want {
		t.Errorf("message: %s", w.Message)
	}
}

func wplaty(owner string, year int, opening any, charge, paid, closing any) parse.PaymentEntry {
	entry := payment(owner, "APT001", year, months(charge))
	entry.OpeningBalance, entry.MonthlyPayments, entry.ClosingBalance = d(opening), months(paid), d(closing)
	return entry
}

func TestWplaty(t *testing.T) {
	cases := []struct {
		name    string
		entries []parse.PaymentEntry
		want    int
	}{
		{"matches", []parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 0)}, 0},
		{"mismatch", []parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 50)}, 1},
		{"positive opening", []parse.PaymentEntry{wplaty("W001", 2024, 200, 100, 100, 200)}, 0},
		{"debt", []parse.PaymentEntry{wplaty("W001", 2024, -50, 100, 150, 0)}, 0},
		{"within tolerance", []parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 0.009)}, 0},
		{"above tolerance", []parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 0.02)}, 1},
		{"empty", nil, 0},
		{"several", []parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 50), wplaty("W002", 2024, 0, 200, 200, 100)}, 2},
	}
	for _, c := range cases {
		requireLen(t, c.name, Wplaty(c.entries), c.want)
	}
	errors := Wplaty([]parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 50)})
	want := "Wpłata W001 (lokal APT001, rok 2024): saldo zamknięcia 50.0000 ≠ 0.0000 + 100.00 - 100.00 = 0.00 (różnica 50.0000)"
	if errors[0].Message != want || errors[0].Kind != "balance-mismatch" {
		t.Errorf("error: %+v", errors[0])
	}
	years := Wplaty([]parse.PaymentEntry{wplaty("W001", 2024, 0, 100, 100, 0), wplaty("W001", 2025, 0, 100, 100, 50)})
	if len(years) != 1 || *years[0].Year != 2025 {
		t.Errorf("years: %+v", years)
	}
}
