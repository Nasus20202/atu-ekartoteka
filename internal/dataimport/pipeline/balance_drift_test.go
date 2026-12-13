package pipeline

import (
	"reflect"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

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
	sums := validate.MonthlyChargeSums{"apt-1": {"202401": dataimport.MustDecimal("120")}}
	targets, queries := DriftTargets(driftMap, []validate.YearEntry{driftEntry("100")})
	if len(queries) != 1 || queries[0].ApartmentID != "apt-1" || queries[0].Year != 2024 || queries[0].DateToFrom.IsZero() {
		t.Errorf("queries: %+v", queries)
	}
	warnings := BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "100", "50")}, sums)
	if len(warnings) != 1 || warnings[0].ApartmentExternalID != "APT001" || *warnings[0].Difference != "70.0000" ||
		!strings.Contains(warnings[0].Message, "saldo otwarcia 100.00") || !strings.Contains(warnings[0].Message, "wyliczone z naliczeń 30.00") {
		t.Errorf("drift: %+v", warnings)
	}
	want := "Lokal APT001 (właściciel W001), rok 2025: saldo otwarcia 100.00 ≠ saldo zamknięcia roku 2024 wyliczone z naliczeń 30.00"
	if warnings[0].Message != want || warnings[0].Kind != dataimport.WarningOpeningBalanceCalculated {
		t.Errorf("message: %s", warnings[0].Message)
	}

	targets, _ = DriftTargets(driftMap, []validate.YearEntry{driftEntry("30")})
	if got := BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "100", "50")}, sums); len(got) != 0 {
		t.Errorf("match: %+v", got)
	}
	targets, _ = DriftTargets(driftMap, []validate.YearEntry{driftEntry("999")})
	if got := BalanceDriftWarnings(targets, nil, nil); len(got) != 0 {
		t.Errorf("no previous year: %+v", got)
	}
	if _, _, ok := ChargeSumsRange(nil); ok {
		t.Error("charge query without rows")
	}
	from, to, _ := ChargeSumsRange([]PreviousPayment{{Year: 2024}, {Year: 2022}})
	if from != "202201" || to != "202412" {
		t.Errorf("range: %s %s", from, to)
	}

	twoMap := map[string]string{"W001#APT001": "apt-1", "W002#APT002": "apt-2"}
	second := validate.YearEntry{ExternalID: "W002", ApartmentCode: "APT002", Year: 2025, OpeningBalance: dataimport.MustDecimal("20")}
	targets, _ = DriftTargets(twoMap, []validate.YearEntry{driftEntry("10"), second})
	warnings = BalanceDriftWarnings(targets, []PreviousPayment{previousPayment("apt-1", "0", "0"), previousPayment("apt-2", "0", "0")}, nil)
	if len(warnings) != 2 || warnings[0].ApartmentExternalID != "APT001" || warnings[1].ApartmentExternalID != "APT002" {
		t.Errorf("each apartment: %+v", warnings)
	}

	targets, queries = DriftTargets(map[string]string{}, []validate.YearEntry{driftEntry("1")})
	if len(targets) != 0 || len(queries) != 0 {
		t.Errorf("no apartment: %+v %+v", targets, queries)
	}
}

func TestRemovalOf(t *testing.T) {
	got := RemovalOf(dataimport.EntityStats{Created: 1, Skipped: 2, Deleted: 12, Total: 10})
	if !reflect.DeepEqual(got, dataimport.ChargeRemoval{Removed: 12, Kept: 8}) {
		t.Errorf("removal: %+v", got)
	}
}
