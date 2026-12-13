package admin

import (
	"net/url"
	"testing"
	"time"
)

func TestBuildAssociationStatsRows(t *testing.T) {
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	last1 := "202506"
	last2 := "202501"
	source := AssociationStatsSource{
		Associations: []AssociationRecord{
			{ID: "hoa-1", Name: "Pierwsza", ApartmentsDataDate: &when},
			{ID: "hoa-2", Name: "Druga"},
		},
		ApartmentCounts: []AssociationCount{
			{HoaID: "hoa-1", Count: 3},
			{HoaID: "hoa-2", Count: 1},
		},
		Apartments: []ApartmentOwner{
			{ID: "apt-1", HoaID: "hoa-1"},
			{ID: "apt-2", HoaID: "hoa-1"},
			{ID: "apt-3", HoaID: "hoa-2"},
		},
		Charges: []ApartmentChargeCount{
			{ApartmentCount: ApartmentCount{ApartmentID: "apt-1", Count: 5}, LastPeriod: &last1},
			{ApartmentCount: ApartmentCount{ApartmentID: "apt-2", Count: 7}, LastPeriod: &last2},
			{ApartmentCount: ApartmentCount{ApartmentID: "apt-x", Count: 100}, LastPeriod: &last1},
			{ApartmentCount: ApartmentCount{ApartmentID: "apt-3", Count: 2}},
		},
		Notifications: []ApartmentCount{{ApartmentID: "apt-1", Count: 4}},
		Payments:      []ApartmentCount{{ApartmentID: "apt-3", Count: 9}},
	}

	rows := BuildAssociationStatsRows(source)
	if len(rows) != 2 {
		t.Fatalf("rows = %d", len(rows))
	}
	first := rows[0]
	if first.ID != "hoa-1" || first.Apartments != 3 || first.Charges != 12 || first.Notifications != 4 {
		t.Errorf("first row = %+v", first)
	}
	if first.LastChargePeriod == nil || *first.LastChargePeriod != "2025-06-01T00:00:00.000Z" {
		t.Errorf("last period = %v", first.LastChargePeriod)
	}
	if first.ApartmentsDataDate == nil {
		t.Errorf("apartments data date missing")
	}
	second := rows[1]
	if second.Charges != 2 || second.Payments != 9 || second.LastChargePeriod != nil || second.ApartmentsDataDate != nil {
		t.Errorf("second row = %+v", second)
	}
}

func TestIsoOrNullAndPeriodToIsoMonth(t *testing.T) {
	if got := IsoOrNull(nil); got != nil {
		t.Errorf("nil date = %v", got)
	}
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	if got := IsoOrNull(&when); got == nil || *got != "2026-01-15T10:30:00.000Z" {
		t.Errorf("date = %v", got)
	}
	period := "202506"
	if got := PeriodToIsoMonth(&period); got == nil || *got != "2025-06-01T00:00:00.000Z" {
		t.Errorf("period = %v", got)
	}
	for _, bad := range []string{"20256", "2025060", "abcdef", "2025-06"} {
		if got := PeriodToIsoMonth(&bad); got != nil {
			t.Errorf("bad period %q = %v", bad, got)
		}
	}
	if got := PeriodToIsoMonth(nil); got != nil {
		t.Errorf("nil period = %v", got)
	}
	twoDigit := "009901"
	if got := PeriodToIsoMonth(&twoDigit); got == nil || *got != "1999-01-01T00:00:00.000Z" {
		t.Errorf("two-digit year period = %v", got)
	}
}

func TestParseUsersQuery(t *testing.T) {
	if result := ParseUsersQuery(url.Values{"role": {"BOGUS"}}); result.Error == "" {
		t.Errorf("invalid role accepted: %+v", result.Query)
	}
	if result := ParseUsersQuery(url.Values{"status": {"MAYBE"}}); result.Error == "" {
		t.Errorf("invalid tenant status accepted")
	}
	if result := ParseUsersQuery(url.Values{"sort": {"bogus"}}); result.Error == "" {
		t.Errorf("invalid sort accepted")
	}
	if result := ParseUsersQuery(url.Values{"order": {"sideways"}}); result.Error == "" {
		t.Errorf("invalid order accepted")
	}

	result := ParseUsersQuery(url.Values{
		"role":   {"ADMIN"},
		"status": {"APPROVED"},
		"page":   {"3"},
		"limit":  {"50"},
		"sort":   {"email"},
		"order":  {"desc"},
		"search": {"jan"},
	})
	if result.Error != "" {
		t.Fatalf("valid query refused: %q", result.Error)
	}
	q := result.Query
	if q.Page != 3 || q.Limit != 50 || q.Status != nil || q.Search == nil || *q.Search != "jan" {
		t.Errorf("query = %+v", q)
	}

	for _, params := range []url.Values{
		{},
		{"page": {"0"}, "limit": {"-2"}},
		{"page": {"abc"}, "limit": {"x"}},
	} {
		fallback := ParseUsersQuery(params)
		if fallback.Query.Page != 1 || fallback.Query.Limit != DefaultUsersPageSize {
			t.Errorf("fallbacks for %v: %+v", params, fallback.Query)
		}
	}
	tenant := ParseUsersQuery(url.Values{"status": {"APPROVED"}})
	if tenant.Query.Status == nil || *tenant.Query.Status != "APPROVED" {
		t.Errorf("tenant status filter = %+v", tenant.Query)
	}
	capped := ParseUsersQuery(url.Values{"limit": {"100000"}})
	if capped.Query.Limit != MaxUsersPageSize {
		t.Errorf("limit cap = %d, want %d", capped.Query.Limit, MaxUsersPageSize)
	}
}
