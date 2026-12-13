package dataimport

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func keptAtMaxShare(removed int) int {
	return int(math.Round(float64(removed) * (1 - ChargeRemovalMaxShare) / ChargeRemovalMaxShare))
}

func TestChargeRemovalShare(t *testing.T) {
	t.Parallel()
	got := ChargeRemovalShare(ChargeRemoval{Removed: 1, Kept: 3})
	assert.InDelta(t, 0.25, got, 1e-9, "share = %v", got)
	got = ChargeRemovalShare(ChargeRemoval{})
	assert.InDelta(t, float64(0), got, 1e-9, "empty share = %v", got)
}

func TestNeedsChargeRemovalConfirmation(t *testing.T) {
	t.Parallel()
	m := ChargeRemovalMinCount
	cases := []struct {
		name      string
		removal   ChargeRemoval
		confirmed int
		want      bool
	}{
		{"nothing removed", ChargeRemoval{Removed: 0, Kept: 50}, 0, false},
		{"below the minimum count, every charge", ChargeRemoval{Removed: m - 1, Kept: 0}, 0, false},
		{"minimum count above the share", ChargeRemoval{Removed: m, Kept: 0}, 0, true},
		{"exactly the maximum share", ChargeRemoval{Removed: m, Kept: keptAtMaxShare(m)}, 0, false},
		{"just above the maximum share", ChargeRemoval{Removed: m, Kept: keptAtMaxShare(m) - 1}, 0, true},
		{"large removal, small share", ChargeRemoval{Removed: 100, Kept: 10_000}, 0, false},
		{"confirmation covers it", ChargeRemoval{Removed: m + 5, Kept: 0}, m + 5, false},
		{"confirmation covers more", ChargeRemoval{Removed: m + 5, Kept: 0}, m + 9, false},
		{"removal grew past the confirmation", ChargeRemoval{Removed: m + 6, Kept: 0}, m + 5, true},
	}
	for _, c := range cases {
		got := NeedsChargeRemovalConfirmation(c.removal, c.confirmed)
		assert.Equal(t, c.want, got, "%s: got %v", c.name, got)
	}
}

func TestCreateEmptyStats(t *testing.T) {
	t.Parallel()
	a, b := CreateEmptyStats(), CreateEmptyStats()
	a.Created = 5
	out, _ := json.Marshal(b)
	assert.Equal(t, `{"created":0,"updated":0,"skipped":0,"deleted":0,"total":0}`, string(out), "stats = %s", out)
}

func TestMapWithConcurrencyKeepsOrder(t *testing.T) {
	t.Parallel()
	double := func(value, _ int) int { return value * 2 }
	got := MapWithConcurrency([]int{}, 2, double)
	assert.Empty(t, got, "empty: %v", got)
	for _, concurrency := range []int{0, -1, 2, 10} {
		got := MapWithConcurrency([]int{1, 2, 3}, concurrency, double)
		assert.Equal(t, []int{2, 4, 6}, got, "concurrency %d: %v", concurrency, got)
	}
}

func TestHOAImportResultJSON(t *testing.T) {
	t.Parallel()
	out, err := json.Marshal(NewHOAImportResult("HOA1"))
	require.NoError(t, err)
	want := `{"hoaId":"HOA1","apartments":{"created":0,"updated":0,"skipped":0,"deleted":0,"total":0},"errors":[],"warnings":[]}`
	assert.Equal(t, want, string(out), "got %s", out)
	record := YearRecord{ApartmentLabel: "a", Status: RecordLast}
	out, _ = json.Marshal(record)
	assert.JSONEq(t, `{"apartmentLabel":"a","ownerId":"","opening":"","closing":"","nextOpening":null,"difference":null,"status":"last","isNew":false}`, string(out), "record: %s", out)
}
