package settlements

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

var codes = []string{"CW", "ZW", "CO"}

func TestGroupByCode(t *testing.T) {
	t.Parallel()
	grouped := map[string]string{
		"Zaliczka CW": "CW", "Wyrównanie zaliczek CW": "CW", "Zaliczka  CO (m3)": "CO",
		"Wyrównanie zaliczki CO ( GJ )": "CO", "ZW": "ZW", "CO 01": "CO",
		// The first occurrence is part of another word, the second stands alone
		"ZCW CW": "CW", "Zaliczka CW/2": "CW",
	}
	for name, want := range grouped {
		got, ok := GroupByCode(name, codes)
		assert.True(t, ok, "%q: got %q %v, want %q", name, got, ok, want)
		assert.Equal(t, want, got, "%q: got %q %v, want %q", name, got, ok, want)
	}
	for _, name := range []string{"Opłata abonamentowa", "Zaliczka COW", "Zaliczka EKOCO", "Zaliczka CW i ZW", "Zaliczka cw", "Zaliczka ŻCW"} {
		got, ok := GroupByCode(name, codes)
		assert.False(t, ok, "%q: grouped under %q", name, got)
	}
	got, _ := GroupByCode("Zaliczka CW", []string{"CW", "CW"})
	assert.Equal(t, "CW", got, "a code listed twice")
	_, ok := GroupByCode("Zaliczka CW", []string{""})
	assert.False(t, ok, "an empty code")
	got, _ = GroupByCode("Zaliczka C.O.", []string{"C.O."})
	assert.Equal(t, "C.O.", got, "special characters")
	_, ok = GroupByCode("Zaliczka CxO", []string{"C.O"})
	assert.False(t, ok, "a dot taken as a pattern")
}

func TestUtilityUnit(t *testing.T) {
	t.Parallel()
	reading := []UnitReading{{Device: "CO 01", Unit: "GJ"}}
	got, _ := UtilityUnit("CO", codes, reading, []string{"Zaliczka CO (m3)"})
	assert.Equal(t, "GJ", got, "meter first: %q", got)
	got, _ = UtilityUnit("CO", codes, nil, []string{"Opłata (szt)", "Zaliczka CO ( m3 )"})
	assert.Equal(t, "m3", got, "brackets: %q", got)
	got, _ = UtilityUnit("CO", codes, nil, []string{"Zaliczka CO (\u00a0m3\u00a0)"})
	assert.Equal(t, "m3", got, "non-breaking spaces around the unit: %q", got)
	_, ok := UtilityUnit("CW", codes, reading, []string{"Zaliczka CW"})
	assert.False(t, ok, "no unit expected")
}

func TestDiffersByAnnotation(t *testing.T) {
	t.Parallel()
	for _, pair := range [][2]string{
		{"Kowalska Anna #5", "Kowalska Anna #5 D"}, {"Kowalska Anna", "Kowalska Anna D"},
		{"Kowalska Anna @1", "Kowalska Anna"}, {"Kowalska Anna P12", "Kowalska Anna 12B"},
		{"Kowalska Anna 5, 6", "Kowalska Anna -"}, {"Żółć Ania", "ŻÓŁĆ  ania Ł"},
	} {
		assert.True(t, DiffersByAnnotation(pair[0], pair[1]), "%q and %q: want true", pair[0], pair[1])
	}
	for _, pair := range [][2]string{
		{"Kowalska Anna", "Kowalska Maria"}, {"Kowalska Anna", "Kowalska Anna i Jan"},
		{"Kowalska Anna", "Nowak Anna"}, {"Kowalska Anna", "Kowalska Anna"}, {"A", "B"},
	} {
		assert.False(t, DiffersByAnnotation(pair[0], pair[1]), "%q and %q: want false", pair[0], pair[1])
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
	t.Parallel()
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
		got := MatchOwner(tt.printed, tt.owners)
		assert.Equal(t, tt.want, got, "%s: got %+v, want %+v", tt.name, got, tt.want)
	}
}

func TestDisplayNames(t *testing.T) {
	t.Parallel()
	for code, name := range map[string]string{"CW": "Ciepła woda", "ZW": "Zimna woda", "CO": "Ogrzewanie", "EE": "EE", "toString": "toString"} {
		got := UtilityName(code)
		assert.Equal(t, name, got, "%s: %q", code, got)
	}
	for basis, name := range map[string]string{
		"Wyrównanie zaliczek CW": "Ciepła woda", "Wyrównanie zaliczek ZW": "Zimna woda",
		"Wyrównanie zaliczki CO ( m3 )": "Ogrzewanie, opłata zmienna", "Wyrównanie zaliczki CO ( GJ )": "Ogrzewanie, opłata zmienna",
		"Wyrównanie zaliczki CO": "Ogrzewanie, opłata zmienna", "Wyrównanie zaliczki COŁ": "ROZLICZENIE",
		"CO opłata stała": "Ogrzewanie, opłata stała", "Opłata za miejsce parkingowe": "Miejsce parkingowe",
		"Utrzymanie dźwigu": "Utrzymanie dźwigu", "Domofon": "ROZLICZENIE",
	} {
		got := AnnualItemName(basis, "ROZLICZENIE")
		assert.Equal(t, name, got, "%s: %q", basis, got)
	}
}

func TestReadingsQuery(t *testing.T) {
	t.Parallel()
	s := func(v string) *string { return &v }
	got := ToReadingsQuery(nil, nil, nil)
	assert.Equal(t, AllReadings, got, "default: %+v", got)
	got = ToReadingsQuery(s("CW 01"), s("startValue"), s("desc"))
	assert.Equal(t, "CW 01", *got.Meter, "known: %+v", got)
	assert.Equal(t, (ReadingSort{Key: "startValue", Direction: "desc"}), got.Sort, "known: %+v", got)
	for _, kd := range [][2]*string{{s("settlementId"), s("asc")}, {s("consumption"), s("sideways")}, {s("consumption"), nil}, {nil, s("asc")}} {
		got := ToReadingsQuery(nil, kd[0], kd[1])
		assert.Equal(t, AllReadings, got, "ignored: %+v", got)
	}
}

func TestRelaxIssues(t *testing.T) {
	t.Parallel()
	for _, kind := range []IssueKind{IssueInconsistent, IssueCharges, IssueOverlap, IssueNotVerified} {
		got := RelaxIssues([]Issue{{Kind: kind, Severity: SeverityError}})
		assert.Equal(t, SeverityWarning, got[0].Severity, "%s kept as error", kind)
	}
	for _, kind := range []IssueKind{IssueUnreadable, IssueUnknownDocument, IssueUnrecognised, IssueMatch, IssueDuplicate, IssueUnstorable} {
		got := RelaxIssues([]Issue{{Kind: kind, Severity: SeverityError}})
		assert.Equal(t, SeverityError, got[0].Severity, "%s relaxed", kind)
	}
}

func TestChargeNames(t *testing.T) {
	t.Parallel()
	names := BasisChargeNames("Wyrównanie  zaliczek CW")
	assert.True(t, names["wyrównanie zaliczek cw"], "%v", names)
	assert.True(t, names["zaliczka cw"], "%v", names)
	assert.Equal(t, 2, len(names), "%v", names)
	assert.True(t, IsAllocationShaped(ChargeRow{Period: "202212", UnitPrice: dec.MustParse("1.00")}), "allocation shape")
	assert.False(t, IsAllocationShaped(ChargeRow{Period: "202211", UnitPrice: dec.MustParse("1")}), "allocation shape")
	assert.Equal(t, "202512", AllocationPeriod("2025-02-28"), "allocation period")
	got := MonthsBetween("2022-11-01", "2023-01-31")
	assert.Equal(t, []string{"202211", "202212", "202301"}, got, "months %v", got)
}

func TestReplacedPeriods(t *testing.T) {
	t.Parallel()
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
	assert.Equal(t, want, got, "got %+v", got)
	got = ReplacedPeriodsOf([]PreparedFile{{Records: []*MatchedRecord{record("2022-05-01", "")}}})
	assert.Equal(t, 0, len(got), "without apartment: %#v", got)
	assert.NotNil(t, got, "without apartment: %#v", got)
}
