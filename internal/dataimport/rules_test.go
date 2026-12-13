package dataimport

import (
	"encoding/json"
	"math"
	"reflect"
	"testing"
)

func keptAtMaxShare(removed int) int {
	return int(math.Round(float64(removed) * (1 - ChargeRemovalMaxShare) / ChargeRemovalMaxShare))
}

func TestChargeRemovalShare(t *testing.T) {
	if got := ChargeRemovalShare(ChargeRemoval{Removed: 1, Kept: 3}); got != 0.25 {
		t.Errorf("share = %v", got)
	}
	if got := ChargeRemovalShare(ChargeRemoval{}); got != 0 {
		t.Errorf("empty share = %v", got)
	}
}

func TestNeedsChargeRemovalConfirmation(t *testing.T) {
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
		if got := NeedsChargeRemovalConfirmation(c.removal, c.confirmed); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}

func TestCreateEmptyStats(t *testing.T) {
	a, b := CreateEmptyStats(), CreateEmptyStats()
	a.Created = 5
	out, _ := json.Marshal(b)
	if string(out) != `{"created":0,"updated":0,"skipped":0,"deleted":0,"total":0}` {
		t.Errorf("stats = %s", out)
	}
}

func TestMapWithConcurrencyKeepsOrder(t *testing.T) {
	double := func(value, _ int) int { return value * 2 }
	if got := MapWithConcurrency([]int{}, 2, double); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
	for _, concurrency := range []int{0, -1, 2, 10} {
		if got := MapWithConcurrency([]int{1, 2, 3}, concurrency, double); !reflect.DeepEqual(got, []int{2, 4, 6}) {
			t.Errorf("concurrency %d: %v", concurrency, got)
		}
	}
}

func TestHOAImportResultJSON(t *testing.T) {
	out, err := json.Marshal(NewHOAImportResult("HOA1"))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"hoaId":"HOA1","apartments":{"created":0,"updated":0,"skipped":0,"deleted":0,"total":0},"errors":[],"warnings":[]}`
	if string(out) != want {
		t.Errorf("got %s", out)
	}
	record := YearRecord{ApartmentLabel: "a", Status: RecordLast}
	out, _ = json.Marshal(record)
	if string(out) != `{"apartmentLabel":"a","ownerId":"","opening":"","closing":"","nextOpening":null,"difference":null,"status":"last","isNew":false}` {
		t.Errorf("record: %s", out)
	}
}
