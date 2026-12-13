package pipeline

import (
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/validate"
)

var driftMap = map[string]string{"W001#APT001": "apt-1"}

func driftEntry(opening string) validate.YearEntry {
	return validate.YearEntry{ExternalID: "W001", ApartmentCode: "APT001", Year: 2025, OpeningBalance: dataimport.MustDecimal(opening)}
}

func previousPayment(apartment, opening, january string) PreviousPayment {
	p := PreviousPayment{ApartmentID: apartment, Year: 2024, OpeningBalance: dataimport.MustDecimal(opening)}
	for i := range p.MonthlyPayments {
		p.MonthlyPayments[i] = decimal.Zero
	}
	p.MonthlyPayments[0] = dataimport.MustDecimal(january)
	return p
}

func TestBalanceDrift(t *testing.T) {
	t.Parallel()
	sums := validate.MonthlyChargeSums{"apt-1": {"202401": dataimport.MustDecimal("120")}}
	targets, queries := DriftTargets(driftMap, []validate.YearEntry{driftEntry("100")})
	assert.Equal(t, 1, len(queries), "queries: %+v", queries)
	assert.Equal(t, "apt-1", queries[0].ApartmentID, "queries: %+v", queries)
	assert.Equal(t, 2024, queries[0].Year, "queries: %+v", queries)
	assert.False(t, queries[0].DateToFrom.IsZero(), "queries: %+v", queries)
	warnings := BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "100", "50")}, sums)
	assert.Equal(t, 1, len(warnings), "drift: %+v", warnings)
	assert.Equal(t, "APT001", warnings[0].ApartmentExternalID, "drift: %+v", warnings)
	assert.Equal(t, "70.0000", *warnings[0].Difference, "drift: %+v", warnings)
	assert.True(t, strings.Contains(warnings[0].Message, "saldo otwarcia 100.00"), "drift: %+v", warnings)
	assert.True(t, strings.Contains(warnings[0].Message, "wyliczone z naliczeń 30.00"), "drift: %+v", warnings)
	want := "Lokal APT001 (właściciel W001), rok 2025: saldo otwarcia 100.00 ≠ saldo zamknięcia roku 2024 wyliczone z naliczeń 30.00"
	assert.Equal(t, want, warnings[0].Message, "message: %s", warnings[0].Message)
	assert.Equal(t, dataimport.WarningOpeningBalanceCalculated, warnings[0].Kind, "message: %s", warnings[0].Message)

	targets, _ = DriftTargets(driftMap, []validate.YearEntry{driftEntry("30")})
	got := BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "100", "50")}, sums)
	assert.Equal(t, 0, len(got), "match: %+v", got)
	targets, _ = DriftTargets(driftMap, []validate.YearEntry{driftEntry("999")})
	got = BalanceDriftWarnings(targets, nil, nil)
	assert.Equal(t, 0, len(got), "no previous year: %+v", got)
	_, _, ok := ChargeSumsRange(nil)
	assert.False(t, ok, "charge query without rows")
	from, to, _ := ChargeSumsRange([]PreviousPayment{{Year: 2024}, {Year: 2022}})
	assert.Equal(t, "202201", from, "range: %s %s", from, to)
	assert.Equal(t, "202412", to, "range: %s %s", from, to)

	twoMap := map[string]string{"W001#APT001": "apt-1", "W002#APT002": "apt-2"}
	second := validate.YearEntry{ExternalID: "W002", ApartmentCode: "APT002", Year: 2025, OpeningBalance: dataimport.MustDecimal("20")}
	targets, _ = DriftTargets(twoMap, []validate.YearEntry{driftEntry("10"), second})
	warnings = BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "0", "0"), previousPayment("apt-2", "0", "0")}, nil)
	assert.Equal(t, 2, len(warnings), "each apartment: %+v", warnings)
	assert.Equal(t, "APT001", warnings[0].ApartmentExternalID, "each apartment: %+v", warnings)
	assert.Equal(t, "APT002", warnings[1].ApartmentExternalID, "each apartment: %+v", warnings)

	targets, queries = DriftTargets(map[string]string{}, []validate.YearEntry{driftEntry("1")})
	assert.Equal(t, 0, len(targets), "no apartment: %+v %+v", targets, queries)
	assert.Equal(t, 0, len(queries), "no apartment: %+v %+v", targets, queries)
}

func TestRemovalOf(t *testing.T) {
	t.Parallel()
	got := RemovalOf(dataimport.EntityStats{Created: 1, Skipped: 2, Deleted: 12, Total: 10})
	assert.Equal(t, dataimport.ChargeRemoval{Removed: 12, Kept: 8}, got, "removal: %+v", got)
}
