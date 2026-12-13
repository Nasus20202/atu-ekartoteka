package validate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/parse"
)

const owner = "W001"

func TestChargesCrossFile(t *testing.T) {
	t.Parallel()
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
		require.Len(t, ChargesCrossFile(c.charges, c.payments), c.want, "%s: %+v", c.name, ChargesCrossFile(c.charges, c.payments))
	}

	warnings := ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202501", 300)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, months(500))})
	require.Len(t, warnings, 1, "%s: %+v", "mismatch", warnings)
	w := warnings[0]
	assert.Equal(t, "APT001", w.ApartmentExternalID, "warning: %+v", w)
	assert.Equal(t, "200.0000", deref(w.Difference), "warning: %+v", w)
	assert.True(t, strings.Contains(w.Message, "Lokal APT001 (właściciel W001), rok 2025"), "warning: %+v", w)
	assert.True(t, strings.Contains(w.Message, "202501"), "warning: %+v", w)
	assert.True(t, strings.HasSuffix(w.Message, dataimport.MonthlyChargesIgnoredNote), "warning: %+v", w)

	december := months()
	warnings = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202512", 500)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, december)})
	require.Len(t, warnings, 1, "%s: %+v", "unsettled december", warnings)
	assert.True(t, strings.Contains(warnings[0].Message, "202512"), "december: %s", warnings[0].Message)

	warnings = ChargesCrossFile(
		[]parse.ChargeEntry{nal(owner, "APT001", "202501", 500), nal(owner, "APT002", "202501", 100)},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(500)), payment(owner, "APT002", 2025, months(200))})
	require.Len(t, warnings, 1, "%s: %+v", "apartments", warnings)
	assert.True(t, strings.Contains(warnings[0].Message, "APT002"), "apartments: %s", warnings[0].Message)
}

func TestChargesCrossFileOwnerChanges(t *testing.T) {
	t.Parallel()
	const former, current, apartment = "W00097", "W00513", "SYM17-SYM17-00000-00009M"
	require.Len(t, ChargesCrossFile(
		[]parse.ChargeEntry{nal(current, apartment, "202601", 1002.65), nal(current, apartment, "202602", 1002.65)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months()), payment(current, apartment, 2026, months(1002.65, 1002.65))}), 0, "%s: %+v", "former owner has none", ChargesCrossFile(
		[]parse.ChargeEntry{nal(current, apartment, "202601", 1002.65), nal(current, apartment, "202602", 1002.65)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months()), payment(current, apartment, 2026, months(1002.65, 1002.65))}))
	require.Len(t, ChargesCrossFile(
		[]parse.ChargeEntry{nal(former, apartment, "202601", 400), nal(current, apartment, "202602", 500)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months(400)), payment(current, apartment, 2026, months(0, 500))}), 0, "%s: %+v", "mid-year change", ChargesCrossFile(
		[]parse.ChargeEntry{nal(former, apartment, "202601", 400), nal(current, apartment, "202602", 500)},
		[]parse.PaymentEntry{payment(former, apartment, 2026, months(400)), payment(current, apartment, 2026, months(0, 500))}))
	warnings := ChargesCrossFile([]parse.ChargeEntry{nal(current, apartment, "202601", 400)}, []parse.PaymentEntry{payment(former, apartment, 2026, months(400))})
	require.Len(t, warnings, 1, "%s: %+v", "other owner's charges", warnings)
	assert.True(t, strings.Contains(warnings[0].Message, "Lokal "+apartment+" (właściciel "+former+"), rok 2026"), "message: %s", warnings[0].Message)
	assert.True(t, strings.Contains(warnings[0].Message, "202601"), "message: %s", warnings[0].Message)
}

func withDescription(entry parse.ChargeEntry, description string) parse.ChargeEntry {
	entry.Description = description
	return entry
}

func TestChargesCrossFileRollup(t *testing.T) {
	t.Parallel()
	warnings := ChargesCrossFile(
		[]parse.ChargeEntry{nal(owner, "APT001", "202501", 100), nal(owner, "APT001", "202502", 100), nal(owner, "APT001", "202503", 100)},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(150, 100, 130))})
	require.Len(t, warnings, 1, "%s: %+v", "rollup", warnings)
	w := warnings[0]
	assert.Equal(t, "80.0000", deref(w.Difference), "rollup: %+v", w)
	assert.Equal(t, dataimport.MonthCounts{Differing: 2}, *w.Months, "rollup: %+v", w)
	assert.Contains(t, w.Message, "2 mies.", "rollup: %+v", w)
	assert.Contains(t, w.Message, "202501", "rollup: %+v", w)
	assert.Contains(t, w.Message, "202503", "rollup: %+v", w)
	assert.NotContains(t, w.Message, "202502", "rollup: %+v", w)

	settlement := withDescription(nal(owner, "APT001", "202504", -80), "Wyrównanie zaliczek CW")
	w = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202504", 500), settlement},
		[]parse.PaymentEntry{payment(owner, "APT001", 2025, months(0, 0, 0, 500))})[0]
	assert.True(t, strings.Contains(w.Message, "różnica -80.00 równa wyrównaniom"), "explained: %+v", w)
	assert.Equal(t, (dataimport.MonthCounts{Differing: 1, ExplainedBySettlement: 1}), *w.Months, "explained: %+v", w)

	w = ChargesCrossFile([]parse.ChargeEntry{nal(owner, "APT001", "202504", 500)}, []parse.PaymentEntry{payment(owner, "APT001", 2025, months(0, 0, 0, 450))})[0]
	assert.False(t, strings.Contains(w.Message, "równa wyrównaniom"), "unexplained: %s", w.Message)
	assert.True(t, strings.Contains(w.Message, "(niewyjaśniona różnica 50.00)"), "unexplained: %s", w.Message)
	assert.False(t, strings.Contains(w.Message, "ujemne pozycje"), "unexplained: %s", w.Message)

	dec := months()
	dec[11] = d(500)
	w = ChargesCrossFile([]parse.ChargeEntry{
		nal(owner, "APT001", "202512", 500),
		withDescription(nal(owner, "APT001", "202512", -80), "Wyrównanie zaliczek CW"),
		withDescription(nal(owner, "APT001", "202512", -16.3), "CO opłata stała"),
		withDescription(nal(owner, "APT001", "202512", -3.7), "Opłata za miejsce parkingowe"),
	}, []parse.PaymentEntry{payment(owner, "APT001", 2025, dec)})[0]
	want := "(niewyjaśniona różnica -20.00; ujemne pozycje bez wyrównań: CO opłata stała -16.30, Opłata za miejsce parkingowe -3.70)"
	assert.False(t, strings.Contains(w.Message, "równa wyrównaniom"), "credits: %s", w.Message)
	assert.True(t, strings.Contains(w.Message, want), "credits: %s", w.Message)
}
