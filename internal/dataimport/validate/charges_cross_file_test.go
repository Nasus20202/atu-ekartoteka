package validate

import (
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

const owner = "W001"

func TestChargesCrossFile(t *testing.T) {
	cases := []struct {
		name     string
		charges  []parse.ChargeEntry
		payments []parse.PaymentEntry
		want     int
	}{
		{"sums match", []parse.ChargeEntry{nal(owner, "APT001", "202501", 300), nal(owner, "APT001", "202501", 200)},
			[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(500))}, 0},
		{"both zero", nil, []parse.PaymentEntry{payment(owner, "APT001", 2025, months())}, 0},
		{"within tolerance", []parse.ChargeEntry{nal(owner, "APT001", "202501", 499.99)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, months(500))}, 0},
		{"empty", nil, nil, 0},
	}
	for _, c := range cases {
		requireLen(t, c.name, ChargesCrossFile(c.charges, c.payments), c.want)
	}

	warnings := ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202501", 300)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, months(500))})
	requireLen(t, "mismatch", warnings, 1)
	w := warnings[0]
	if w.ApartmentExternalID != "APT001" || deref(w.Difference) != "200.0000" || !strings.Contains(w.Message, "Lokal APT001 (właściciel W001), rok 2025") ||
		!strings.Contains(w.Message, "202501") || !strings.HasSuffix(w.Message, dataimport.MonthlyChargesIgnoredNote) {
		t.Errorf("warning: %+v", w)
	}

	december := months()
	warnings = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202512", 500)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, december)})
	requireLen(t, "unsettled december", warnings, 1)
	if !strings.Contains(warnings[0].Message, "202512") {
		t.Errorf("december: %s", warnings[0].Message)
	}

	warnings = ChargesCrossFile(
		[]parse.ChargeEntry{nal(owner, "APT001", "202501", 500), nal(owner, "APT002", "202501", 100)},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(500)), payment(owner, "APT002", 2025, months(200))})
	requireLen(t, "apartments", warnings, 1)
	if !strings.Contains(warnings[0].Message, "APT002") {
		t.Errorf("apartments: %s", warnings[0].Message)
	}
}

func TestChargesCrossFileOwnerChanges(t *testing.T) {
	const former, current, apartment = "W00097", "W00513", "SYM17-SYM17-00000-00009M"
	requireLen(t, "former owner has none", ChargesCrossFile(
		[]parse.ChargeEntry{nal(current, apartment, "202601", 1002.65), nal(current, apartment, "202602", 1002.65)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months()), payment(current, apartment, 2026, months(1002.65, 1002.65))}), 0)
	requireLen(t, "mid-year change", ChargesCrossFile(
		[]parse.ChargeEntry{nal(former, apartment, "202601", 400), nal(current, apartment, "202602", 500)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months(400)), payment(current, apartment, 2026, months(0, 500))}), 0)
	warnings := ChargesCrossFile([]parse.ChargeEntry{nal(current, apartment, "202601", 400)}, []parse.PaymentEntry{payment(former, apartment, 2026, months(400))})
	requireLen(t, "other owner's charges", warnings, 1)
	if !strings.Contains(warnings[0].Message, "Lokal "+apartment+" (właściciel "+former+"), rok 2026") || !strings.Contains(warnings[0].Message, "202601") {
		t.Errorf("message: %s", warnings[0].Message)
	}
}

func withDescription(entry parse.ChargeEntry, description string) parse.ChargeEntry {
	entry.Description = description
	return entry
}

func TestChargesCrossFileRollup(t *testing.T) {
	warnings := ChargesCrossFile(
		[]parse.ChargeEntry{nal(owner, "APT001", "202501", 100), nal(owner, "APT001", "202502", 100), nal(owner, "APT001", "202503", 100)},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(150, 100, 130))})
	requireLen(t, "rollup", warnings, 1)
	w := warnings[0]
	if deref(w.Difference) != "80.0000" || *w.Months != (dataimport.MonthCounts{Differing: 2}) || !strings.Contains(w.Message, "2 mies.") ||
		!strings.Contains(w.Message, "202501") || !strings.Contains(w.Message, "202503") || strings.Contains(w.Message, "202502") {
		t.Errorf("rollup: %+v", w)
	}

	settlement := withDescription(nal(owner, "APT001", "202504", -80), "Wyrównanie zaliczek CW")
	w = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202504", 500), settlement},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(0, 0, 0, 500))})[0]
	if !strings.Contains(w.Message, "różnica -80.00 równa wyrównaniom") || *w.Months != (dataimport.MonthCounts{Differing: 1, ExplainedBySettlement: 1}) {
		t.Errorf("explained: %+v", w)
	}

	w = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202504", 500)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, months(0, 0, 0, 450))})[0]
	if strings.Contains(w.Message, "równa wyrównaniom") || !strings.Contains(w.Message, "(niewyjaśniona różnica 50.00)") || strings.Contains(w.Message, "ujemne pozycje") {
		t.Errorf("unexplained: %s", w.Message)
	}

	dec := months()
	dec[11] = d(500)
	w = ChargesCrossFile([]parse.ChargeEntry{
		nal(owner, "APT001", "202512", 500),
		withDescription(nal(owner, "APT001", "202512", -80), "Wyrównanie zaliczek CW"),
		withDescription(nal(owner, "APT001", "202512", -16.3), "CO opłata stała"),
		withDescription(nal(owner, "APT001", "202512", -3.7), "Opłata za miejsce parkingowe"),
	}, []parse.PaymentEntry{payment(owner, "APT001", 2025, dec)})[0]
	want := "(niewyjaśniona różnica -20.00; ujemne pozycje bez wyrównań: CO opłata stała -16.30, Opłata za miejsce parkingowe -3.70)"
	if strings.Contains(w.Message, "równa wyrównaniom") || !strings.Contains(w.Message, want) {
		t.Errorf("credits: %s", w.Message)
	}
}
