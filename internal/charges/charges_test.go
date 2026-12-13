package charges

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

func TestDtoDecimals(t *testing.T) {
	t.Parallel()
	dto := ToDisplayDto(Display{
		Quantity: dec.MustParse("1.5000"), UnitPrice: dec.MustParse("12.3400"), TotalAmount: dec.MustParse("18.5100"),
		DateFrom: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC), DateTo: time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC),
	})
	assert.Equal(t, "1.5", dto.Quantity.String(), "amounts: %+v", dto)
	assert.Equal(t, "12.34", dto.UnitPrice.String(), "amounts: %+v", dto)
	assert.Equal(t, "18.51", dto.TotalAmount.String(), "amounts: %+v", dto)
}

func TestToPdfItemDto(t *testing.T) {
	t.Parallel()
	item := ToPdfItemDto(DisplayDto{ID: "charge-1", Description: "Czynsz", Unit: "m2"})
	assert.Equal(t, "charge-1", item.ID, "got %+v", item)
	assert.Equal(t, "Czynsz", item.Description, "got %+v", item)
	assert.Equal(t, "m2", item.Unit, "got %+v", item)
}

func TestDashboardPeriods(t *testing.T) {
	t.Parallel()
	cases := []struct {
		now             time.Time
		current, before string
	}{
		{time.Date(2025, 6, 15, 12, 0, 0, 0, time.Local), "202506", "202505"},
		{time.Date(2025, 1, 1, 0, 0, 0, 0, time.Local), "202501", "202412"},
		{time.Date(2025, 3, 31, 12, 0, 0, 0, time.Local), "202503", "202502"},
	}
	for _, c := range cases {
		got := GetDashboardPeriods(c.now)
		assert.Equal(t, c.current, got.CurrentPeriod, "%v: %+v", c.now, got)
		assert.Equal(t, c.before, got.PreviousPeriod, "%v: %+v", c.now, got)
	}
}

func TestPeriodTotal(t *testing.T) {
	t.Parallel()
	totals := TotalsByPeriod{"202501": {Count: 3, Total: decimal.NewFromInt(450)}}
	got := totals.Of("202501")
	assert.Equal(t, 3, got.Count, "stored: %+v", got)
	assert.True(t, got.Total.Equal(decimal.NewFromInt(450)), "stored: %+v", got)
	got = totals.Of("202412")
	assert.Equal(t, 0, got.Count, "zero for a period without charges: %+v", got)
	assert.Equal(t, "0.00", got.Total.StringFixed(2), "zero for a period without charges: %+v", got)
}

func TestSortedPeriods(t *testing.T) {
	t.Parallel()
	got := SortedPeriods(map[string][]DisplayDto{"202501": nil, "202503": nil, "202412": nil})
	assert.Equal(t, []string{"202503", "202501", "202412"}, got, "got %v", got)
}

func TestToActivePeriod(t *testing.T) {
	t.Parallel()
	got := ToActivePeriod("2025-03")
	assert.NotNil(t, got, "got %v", got)
	assert.Equal(t, "202503", *got, "got %v", got)
	assert.Nil(t, ToActivePeriod(""), "no month, no period")
}

func TestToPeriodItemDto(t *testing.T) {
	t.Parallel()
	charge := Charge{
		ID: "c1", Period: "202506", Description: "Woda", Unit: "m3",
		Quantity: decimal.NewFromInt(2), UnitPrice: decimal.RequireFromString("4.85"),
		TotalAmount: decimal.RequireFromString("9.70"),
		DateFrom:    time.Date(2025, 6, 1, 0, 0, 0, 0, time.UTC),
		DateTo:      time.Date(2025, 6, 30, 0, 0, 0, 0, time.UTC),
	}
	dto := ToPeriodItemDto(charge)
	assert.Equal(t, "c1", dto.ID, "dto = %+v", dto)
	assert.Equal(t, "202506", dto.Period, "dto = %+v", dto)
	assert.Equal(t, "Woda", dto.Description, "dto = %+v", dto)
	assert.Equal(t, "9.7", dto.TotalAmount.String(), "dto = %+v", dto)
}
