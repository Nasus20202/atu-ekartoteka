package admin

import (
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildAssociationStatsRows(t *testing.T) {
	t.Parallel()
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
	require.Equal(t, 2, len(rows), "rows = %d", len(rows))
	first := rows[0]
	assert.Equal(t, "hoa-1", first.ID, "first row = %+v", first)
	assert.Equal(t, 3, first.Apartments, "first row = %+v", first)
	assert.Equal(t, 12, first.Charges, "first row = %+v", first)
	assert.Equal(t, 4, first.Notifications, "first row = %+v", first)
	assert.NotNil(t, first.LastChargePeriod, "last period = %v", first.LastChargePeriod)
	assert.Equal(t, "2025-06-01T00:00:00.000Z", *first.LastChargePeriod, "last period = %v", first.LastChargePeriod)
	assert.NotNil(t, first.ApartmentsDataDate, "apartments data date missing")
	second := rows[1]
	assert.Equal(t, 2, second.Charges, "second row = %+v", second)
	assert.Equal(t, 9, second.Payments, "second row = %+v", second)
	assert.Nil(t, second.LastChargePeriod, "second row = %+v", second)
	assert.Nil(t, second.ApartmentsDataDate, "second row = %+v", second)
}

func TestIsoOrNullAndPeriodToIsoMonth(t *testing.T) {
	t.Parallel()
	got := IsoOrNull(nil)
	assert.Nil(t, got, "nil date = %v", got)
	when := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)
	got = IsoOrNull(&when)
	assert.NotNil(t, got, "date = %v", got)
	assert.Equal(t, "2026-01-15T10:30:00.000Z", *got, "date = %v", got)
	period := "202506"
	got = PeriodToIsoMonth(&period)
	assert.NotNil(t, got, "period = %v", got)
	assert.Equal(t, "2025-06-01T00:00:00.000Z", *got, "period = %v", got)
	for _, bad := range []string{"20256", "2025060", "abcdef", "2025-06"} {
		got := PeriodToIsoMonth(&bad)
		assert.Nil(t, got, "bad period %q = %v", bad, got)
	}
	got = PeriodToIsoMonth(nil)
	assert.Nil(t, got, "nil period = %v", got)
	twoDigit := "009901"
	got = PeriodToIsoMonth(&twoDigit)
	assert.NotNil(t, got, "two-digit year period = %v", got)
	assert.Equal(t, "1999-01-01T00:00:00.000Z", *got, "two-digit year period = %v", got)
}

func TestParseUsersQuery(t *testing.T) {
	t.Parallel()
	result := ParseUsersQuery(url.Values{"role": {"BOGUS"}})
	assert.NotEqual(t, "", result.Error, "invalid role accepted: %+v", result.Query)
	result = ParseUsersQuery(url.Values{"status": {"MAYBE"}})
	assert.NotEqual(t, "", result.Error, "invalid tenant status accepted")
	result = ParseUsersQuery(url.Values{"sort": {"bogus"}})
	assert.NotEqual(t, "", result.Error, "invalid sort accepted")
	result = ParseUsersQuery(url.Values{"order": {"sideways"}})
	assert.NotEqual(t, "", result.Error, "invalid order accepted")

	result = ParseUsersQuery(url.Values{
		"role":   {"ADMIN"},
		"status": {"APPROVED"},
		"page":   {"3"},
		"limit":  {"50"},
		"sort":   {"email"},
		"order":  {"desc"},
		"search": {"jan"},
	})
	require.Equal(t, "", result.Error, "valid query refused: %q", result.Error)
	q := result.Query
	assert.Equal(t, int64(3), q.Page, "query = %+v", q)
	assert.Equal(t, int64(50), q.Limit, "query = %+v", q)
	assert.Nil(t, q.Status, "query = %+v", q)
	assert.NotNil(t, q.Search, "query = %+v", q)
	assert.Equal(t, "jan", *q.Search, "query = %+v", q)

	for _, params := range []url.Values{
		{},
		{"page": {"0"}, "limit": {"-2"}},
		{"page": {"abc"}, "limit": {"x"}},
	} {
		fallback := ParseUsersQuery(params)
		assert.Equal(t, int64(1), fallback.Query.Page, "fallbacks for %v: %+v", params, fallback.Query)
		assert.Equal(t, int64(DefaultUsersPageSize), fallback.Query.Limit, "fallbacks for %v: %+v", params, fallback.Query)
	}
	tenant := ParseUsersQuery(url.Values{"status": {"APPROVED"}})
	assert.NotNil(t, tenant.Query.Status, "tenant status filter = %+v", tenant.Query)
	assert.EqualValues(t, "APPROVED", *tenant.Query.Status, "tenant status filter = %+v", tenant.Query)
	capped := ParseUsersQuery(url.Values{"limit": {"100000"}})
	assert.Equal(t, int64(MaxUsersPageSize), capped.Query.Limit, "limit cap = %d, want %d", capped.Query.Limit, MaxUsersPageSize)
}
