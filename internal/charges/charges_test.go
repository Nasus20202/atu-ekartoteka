package charges

import (
	"slices"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

func TestDtoDecimals(t *testing.T) {
	dto := ToDisplayDto(Display{
		Quantity: dec.MustParse("1.5000"), UnitPrice: dec.MustParse("12.3400"), TotalAmount: dec.MustParse("18.5100"),
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), DateTo: time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC),
	})
	if dto.Quantity.String() != "1.5" || dto.UnitPrice.String() != "12.34" || dto.TotalAmount.String() != "18.51" {
		t.Errorf("amounts: %+v", dto)
	}
}

func TestToPdfItemDto(t *testing.T) {
	item := ToPdfItemDto(DisplayDto{ID: "charge-1", Description: "Czynsz", Unit: "m2"})
	if item.ID != "charge-1" || item.Description != "Czynsz" || item.Unit != "m2" {
		t.Errorf("got %+v", item)
	}
}

func TestDashboardPeriods(t *testing.T) {
	cases := []struct {
		now             time.Time
		current, before string
	}{
		{time.Date(2025, 6, 15, 12, 0, 0, 0, time.Local), "202506", "202505"},
		{time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local), "202501", "202412"},
		{time.Date(2025, 3, 31, 12, 0, 0, 0, time.Local), "202503", "202502"},
	}
	for _, c := range cases {
		if got := GetDashboardPeriods(c.now); got.CurrentPeriod != c.current || got.PreviousPeriod != c.before {
			t.Errorf("%v: %+v", c.now, got)
		}
	}
}

func TestPeriodTotal(t *testing.T) {
	totals := TotalsByPeriod{"202501": {Count: 3, Total: decimal.NewFromInt(450)}}
	if got := totals.Of("202501"); got.Count != 3 || !got.Total.Equal(decimal.NewFromInt(450)) {
		t.Errorf("stored: %+v", got)
	}
	if got := totals.Of("202412"); got.Count != 0 || got.Total.StringFixed(2) != "0.00" {
		t.Errorf("zero for a period without charges: %+v", got)
	}
}

func TestSortedPeriods(t *testing.T) {
	got := SortedPeriods(map[string][]DisplayDto{"202501": nil, "202503": nil, "202412": nil})
	if !slices.Equal(got, []string{"202503", "202501", "202412"}) {
		t.Errorf("got %v", got)
	}
}

func TestToActivePeriod(t *testing.T) {
	if got := ToActivePeriod("2025-03"); got == nil || *got != "202503" {
		t.Errorf("got %v", got)
	}
	if ToActivePeriod("") != nil {
		t.Error("no month, no period")
	}
}

func TestToPeriodItemDto(t *testing.T) {
	charge := Charge{
		ID: "c1", Period: "202506", Description: "Woda", Unit: "m3",
		Quantity: decimal.NewFromInt(2), UnitPrice: decimal.RequireFromString("4.85"),
		TotalAmount: decimal.RequireFromString("9.70"),
		DateFrom:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		DateTo:      time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC),
	}
	dto := ToPeriodItemDto(charge)
	if dto.ID != "c1" || dto.Period != "202506" || dto.Description != "Woda" || dto.TotalAmount.String() != "9.7" {
		t.Errorf("dto = %+v", dto)
	}
}
