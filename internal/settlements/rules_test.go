package settlements

import (
	"reflect"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

var codes = []string{"CW", "ZW", "CO"}

func TestGroupByCode(t *testing.T) {
	grouped := map[string]string{
		"Zaliczka CW": "CW", "Wyrównanie zaliczek CW": "CW", "Zaliczka  CO (m3)": "CO",
		"Wyrównanie zaliczki CO ( GJ )": "CO", "ZW": "ZW", "CO 01": "CO",
		// The first occurrence is part of another word, the second stands alone
		"ZCW CW": "CW", "Zaliczka CW/2": "CW",
	}
	for name, want := range grouped {
		if got, ok := GroupByCode(name, codes); !ok || got != want {
			t.Errorf("%q: got %q %v, want %q", name, got, ok, want)
		}
	}
	for _, name := range []string{"Opłata abonamentowa", "Zaliczka COW", "Zaliczka EKOCO", "Zaliczka CW i ZW", "Zaliczka cw", "Zaliczka ŻCW"} {
		if got, ok := GroupByCode(name, codes); ok {
			t.Errorf("%q: grouped under %q", name, got)
		}
	}
	if got, _ := GroupByCode("Zaliczka CW", []string{"CW", "CW"}); got != "CW" {
		t.Error("a code listed twice")
	}
	if _, ok := GroupByCode("Zaliczka CW", []string{""}); ok {
		t.Error("an empty code")
	}
	if got, _ := GroupByCode("Zaliczka C.O.", []string{"C.O."}); got != "C.O." {
		t.Error("special characters")
	}
	if _, ok := GroupByCode("Zaliczka CxO", []string{"C.O"}); ok {
		t.Error("a dot taken as a pattern")
	}
}

func TestUtilityUnit(t *testing.T) {
	reading := []UnitReading{{Device: "CO 01", Unit: "GJ"}}
	if got, _ := UtilityUnit("CO", codes, reading, []string{"Zaliczka CO (m3)"}); got != "GJ" {
		t.Errorf("meter first: %q", got)
	}
	if got, _ := UtilityUnit("CO", codes, nil, []string{"Opłata (szt)", "Zaliczka CO ( m3 )"}); got != "m3" {
		t.Errorf("brackets: %q", got)
	}
	if got, _ := UtilityUnit("CO", codes, nil, []string{"Zaliczka CO (\u00a0m3\u00a0)"}); got != "m3" {
		t.Errorf("non-breaking spaces around the unit: %q", got)
	}
	if _, ok := UtilityUnit("CW", codes, reading, []string{"Zaliczka CW"}); ok {
		t.Error("no unit expected")
	}
}

func TestDiffersByAnnotation(t *testing.T) {
	for _, pair := range [][2]string{
		{"Kowalska Anna #5", "Kowalska Anna #5 D"}, {"Kowalska Anna", "Kowalska Anna D"},
		{"Kowalska Anna @1", "Kowalska Anna"}, {"Kowalska Anna P12", "Kowalska Anna 12B"},
		{"Kowalska Anna 5, 6", "Kowalska Anna -"}, {"Żółć Ania", "ŻÓŁĆ  ania Ł"},
	} {
		if !DiffersByAnnotation(pair[0], pair[1]) {
			t.Errorf("%q and %q: want true", pair[0], pair[1])
		}
	}
	for _, pair := range [][2]string{
		{"Kowalska Anna", "Kowalska Maria"}, {"Kowalska Anna", "Kowalska Anna i Jan"},
		{"Kowalska Anna", "Nowak Anna"}, {"Kowalska Anna", "Kowalska Anna"}, {"A", "B"},
	} {
		if DiffersByAnnotation(pair[0], pair[1]) {
			t.Errorf("%q and %q: want false", pair[0], pair[1])
		}
	}
}

func owners(names ...any) []*string {
	out := make([]*string, len(names))
	for i, n := range names {
		if s, ok := n.(string); ok {
			out[i] = &s
		}
	}
	return out
}

func TestMatchOwner(t *testing.T) {
	tests := []struct {
		name    string
		printed string
		owners  []*string
		want    OwnerMatch
	}{
		{"ignores letter case and repeated spaces", "KOWALSKA  Anna", owners("Nowak Jan", "Kowalska Anna"), OwnerMatch{OwnerExact, 1}},
		{"picks the former owner", "Nowak Jan", owners("Kowalska Anna", "Nowak Jan"), OwnerMatch{OwnerExact, 1}},
		{"prefers the exact name", "Nowak Jan", owners("Nowak Jan D", "Nowak Jan"), OwnerMatch{OwnerExact, 1}},
		{"annotation", "Nowak Jan D", owners("Nowak Jan #5"), OwnerMatch{OwnerAnnotation, 0}},
		{"no candidate", "Nowak Jan", owners(), OwnerMatch{OwnerNone, -1}},
		{"another owner", "Nowak Jan", owners("Kowalska Anna"), OwnerMatch{OwnerNone, -1}},
		{"no owner", "Nowak Jan", owners(nil), OwnerMatch{OwnerNone, -1}},
		{"two equal names", "Nowak Jan", owners("Nowak Jan", "Nowak  jan"), OwnerMatch{OwnerAmbiguous, -1}},
		{"two annotated names", "Nowak Jan", owners("Nowak Jan A", "Nowak Jan B"), OwnerMatch{OwnerAmbiguous, -1}},
	}
	for _, tt := range tests {
		if got := MatchOwner(tt.printed, tt.owners); got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestDisplayNames(t *testing.T) {
	for code, name := range map[string]string{"CW": "Ciepła woda", "ZW": "Zimna woda", "CO": "Ogrzewanie", "EE": "EE", "toString": "toString"} {
		if got := UtilityName(code); got != name {
			t.Errorf("%s: %q", code, got)
		}
	}
	for basis, name := range map[string]string{
		"Wyrównanie zaliczek CW": "Ciepła woda", "Wyrównanie zaliczek ZW": "Zimna woda",
		"Wyrównanie zaliczki CO ( m3 )": "Ogrzewanie, opłata zmienna", "Wyrównanie zaliczki CO ( GJ )": "Ogrzewanie, opłata zmienna",
		"Wyrównanie zaliczki CO": "Ogrzewanie, opłata zmienna", "Wyrównanie zaliczki COŁ": "ROZLICZENIE",
		"CO opłata stała": "Ogrzewanie, opłata stała", "Opłata za miejsce parkingowe": "Miejsce parkingowe",
		"Utrzymanie dźwigu": "Utrzymanie dźwigu", "Domofon": "ROZLICZENIE",
	} {
		if got := AnnualItemName(basis, "ROZLICZENIE"); got != name {
			t.Errorf("%s: %q", basis, got)
		}
	}
}

func TestReadingsQuery(t *testing.T) {
	s := func(v string) *string { return &v }
	if got := ToReadingsQuery(nil, nil, nil); !reflect.DeepEqual(got, AllReadings) {
		t.Errorf("default: %+v", got)
	}
	got := ToReadingsQuery(s("CW 01"), s("startValue"), s("desc"))
	if *got.Meter != "CW 01" || got.Sort != (ReadingSort{Key: "startValue", Direction: "desc"}) {
		t.Errorf("known: %+v", got)
	}
	for _, kd := range [][2]*string{{s("settlementId"), s("asc")}, {s("consumption"), s("sideways")}, {s("consumption"), nil}, {nil, s("asc")}} {
		if got := ToReadingsQuery(nil, kd[0], kd[1]); !reflect.DeepEqual(got, AllReadings) {
			t.Errorf("ignored: %+v", got)
		}
	}
}

func TestRelaxIssues(t *testing.T) {
	for _, kind := range []IssueKind{IssueInconsistent, IssueCharges, IssueOverlap, IssueNotVerified} {
		if got := RelaxIssues([]Issue{{Kind: kind, Severity: SeverityError}}); got[0].Severity != SeverityWarning {
			t.Errorf("%s kept as error", kind)
		}
	}
	for _, kind := range []IssueKind{IssueUnreadable, IssueUnknownDocument, IssueUnrecognised, IssueMatch, IssueDuplicate, IssueUnstorable} {
		if got := RelaxIssues([]Issue{{Kind: kind, Severity: SeverityError}}); got[0].Severity != SeverityError {
			t.Errorf("%s relaxed", kind)
		}
	}
}

func TestChargeNames(t *testing.T) {
	names := BasisChargeNames("Wyrównanie  zaliczek CW")
	if !names["wyrównanie zaliczek cw"] || !names["zaliczka cw"] || len(names) != 2 {
		t.Errorf("%v", names)
	}
	if !IsAllocationShaped(ChargeRow{Period: "202212", UnitPrice: dec.MustParse("1.00")}) ||
		IsAllocationShaped(ChargeRow{Period: "202211", UnitPrice: dec.MustParse("1")}) {
		t.Error("allocation shape")
	}
	if AllocationPeriod("2025-02-28") != "202512" {
		t.Error("allocation period")
	}
	if got := MonthsBetween("2022-11-01", "2023-01-31"); !reflect.DeepEqual(got, []string{"202211", "202212", "202301"}) {
		t.Errorf("months %v", got)
	}
}

func TestReplacedPeriods(t *testing.T) {
	record := func(from, hoa string) *MatchedRecord {
		m := &MatchedRecord{SettlementRecord: SettlementRecord{Type: DocumentUtility,
			Utility: &ParsedUtilityRecord{PeriodFrom: from, PeriodTo: "2022-09-30"}}}
		if hoa != "" {
			m.Apartment = &ApartmentCandidate{ID: "apartment-1", HomeownersAssociationID: hoa}
		}
		return m
	}
	got := ReplacedPeriodsOf([]PreparedFile{
		{Records: []*MatchedRecord{record("2022-05-01", "hoa-1"), record("2022-05-01", "hoa-1")}},
		{Records: []*MatchedRecord{record("2022-01-01", "hoa-1"), record("2022-05-01", "hoa-2")}},
	})
	want := []ReplacedPeriods{
		{DocumentUtility, "hoa-1", []StoredPeriod{{"2022-05-01", "2022-09-30"}, {"2022-01-01", "2022-09-30"}}},
		{DocumentUtility, "hoa-2", []StoredPeriod{{"2022-05-01", "2022-09-30"}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got := ReplacedPeriodsOf([]PreparedFile{{Records: []*MatchedRecord{record("2022-05-01", "")}}}); len(got) != 0 || got == nil {
		t.Errorf("without apartment: %#v", got)
	}
}
