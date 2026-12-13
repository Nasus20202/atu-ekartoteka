package payments

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

func months(values map[int]string) Months {
	var result Months
	for index, value := range values {
		result[index] = dec.MustParse(value)
	}
	return result
}

func indexes(list []NonEmptyMonth) []int {
	result := []int{}
	for _, month := range list {
		result = append(result, month.MonthIndex)
	}
	return result
}

func TestNonEmptyMonths(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name      string
		year      int
		payments  Months
		charges   Months
		maxPeriod string
		want      []int
	}{
		{"all-zero year", 2024, Months{}, Months{}, "", []int{}},
		{"only non-empty months in order", 2024, months(map[int]string{0: "100.0000"}), months(map[int]string{2: "50.0000"}), "", []int{0, 2}},
		{"0.0000 is zero", 2024, months(map[int]string{0: "0.0000", 1: "0.0001"}), months(map[int]string{0: "0.0000"}), "", []int{1}},
		{"no year is year 0, inside", 0, months(map[int]string{0: "1"}), Months{}, "001", []int{0}},
		{"no year is year 0, outside", 0, months(map[int]string{0: "1"}), Months{}, "000", []int{}},
		{"filters months after maxPeriod", 2024, months(map[int]string{2: "100", 5: "200", 10: "300"}), Months{}, "202405", []int{2}},
		{"all months without maxPeriod", 2024, months(map[int]string{0: "100", 5: "200"}), Months{}, "", []int{0, 5}},
		{"includes the boundary month", 2024, months(map[int]string{4: "100", 5: "200"}), Months{}, "202405", []int{4}},
	}
	for _, c := range cases {
		got := indexes(NonEmptyMonths(c.year, c.payments, c.charges, c.maxPeriod))
		assert.Equal(t, c.want, got, "%s: got %v, want %v", c.name, got, c.want)
	}

	subGrosz := NonEmptyMonths(2024, Months{}, months(map[int]string{3: "42.0725"}), "")
	got := subGrosz[0].Charges.StringFixed(4)
	assert.Equal(t, "42.0725", got, "sub-grosz value: %s", got)
}

func TestPaymentTotals(t *testing.T) {
	t.Parallel()
	zero := PaymentTotals(Months{}, Months{}, decimal.Zero, decimal.Zero)
	for _, value := range []decimal.Decimal{zero.YearPayments, zero.YearCharges, zero.TotalPayments, zero.TotalCharges} {
		assert.Equal(t, "0.00", value.StringFixed(2), "zero record: %s", value)
	}

	surplus := PaymentTotals(months(map[int]string{0: "800.00"}), months(map[int]string{0: "889.20"}), dec.MustParse("80.65"), decimal.Zero)
	assert.Equal(t, "800.00", surplus.YearPayments.StringFixed(2), "opening surplus: %+v", surplus)
	assert.Equal(t, "880.65", surplus.TotalPayments.StringFixed(2), "opening surplus: %+v", surplus)
	assert.Equal(t, "889.20", surplus.YearCharges.StringFixed(2), "opening surplus: %+v", surplus)
	assert.Equal(t, "889.20", surplus.TotalCharges.StringFixed(2), "opening surplus: %+v", surplus)

	debt := PaymentTotals(Months{}, months(map[int]string{2: "1000.00"}), decimal.Zero, dec.MustParse("120.00"))
	assert.Equal(t, "1000.00", debt.YearCharges.StringFixed(2), "opening debt: %+v", debt)
	assert.Equal(t, "1120.00", debt.TotalCharges.StringFixed(2), "opening debt: %+v", debt)
	assert.Equal(t, "0.00", debt.TotalPayments.StringFixed(2), "opening debt: %+v", debt)

	closing := PaymentTotals(months(map[int]string{0: "800.00"}), months(map[int]string{0: "889.20", 9: "945.78"}), dec.MustParse("80.65"), decimal.Zero)
	got := closing.TotalPayments.Sub(closing.TotalCharges).StringFixed(2)
	assert.Equal(t, "-954.33", got, "closing balance: %s", got)
}

func sums(entries map[string]string) map[string]decimal.Decimal {
	result := map[string]decimal.Decimal{}
	for key, value := range entries {
		result[key] = dec.MustParse(value)
	}
	return result
}

func TestComputeFigures(t *testing.T) {
	t.Parallel()
	perMonth := ComputeFigures(2025, decimal.Zero, Months{}, sums(map[string]string{"202504": "420", "202501": "500"}), "202512")
	assert.True(t, perMonth.MonthlyCharges[0].Equal(dec.MustParse("500")), "monthly charges: %v", perMonth.MonthlyCharges)
	assert.True(t, perMonth.MonthlyCharges[3].Equal(dec.MustParse("420")), "monthly charges: %v", perMonth.MonthlyCharges)
	assert.True(t, perMonth.MonthlyCharges[1].IsZero(), "monthly charges: %v", perMonth.MonthlyCharges)

	closing := ComputeFigures(2025, dec.MustParse("100"), months(map[int]string{0: "600", 1: "600"}), sums(map[string]string{"202501": "750", "202502": "750"}), "202512")
	assert.True(t, closing.ClosingBalance.Equal(dec.MustParse("-200")), "closing balance: %s", closing.ClosingBalance)

	running := ComputeFigures(2025, dec.MustParse("100"), months(map[int]string{1: "300"}), sums(map[string]string{"202501": "150", "202502": "150"}), "202512")
	for index, want := range []string{"-50", "100", "100"} {
		assert.True(t, running.MonthlyBalances[index].Equal(dec.MustParse(want)), "running balance %d: %s", index, running.MonthlyBalances[index])
	}

	cutoff := ComputeFigures(2025, decimal.Zero, Months{}, sums(map[string]string{"202503": "100", "202504": "100"}), "202503")
	assert.True(t, cutoff.MonthlyCharges[3].IsZero(), "after max period: %+v", cutoff)
	assert.True(t, cutoff.ClosingBalance.Equal(dec.MustParse("-100")), "after max period: %+v", cutoff)

	none := ComputeFigures(2025, dec.MustParse("42"), Months{}, nil, "202512")
	assert.True(t, none.ClosingBalance.Equal(dec.MustParse("42")), "no charges: %s", none.ClosingBalance)
	for _, balance := range none.MonthlyBalances {
		assert.True(t, balance.Equal(dec.MustParse("42")), "balance without charges: %s", balance)
	}

	derived := ComputeFigures(2025, dec.MustParse("10"), months(map[int]string{0: "100"}), sums(map[string]string{"202501": "30"}), "202512")
	assert.True(t, derived.MonthlyCharges[0].Equal(dec.MustParse("30")), "derived figures: %+v", derived)
	assert.True(t, derived.ClosingBalance.Equal(dec.MustParse("80")), "derived figures: %+v", derived)

	unchained := ComputeFigures(2026, dec.MustParse("500"), Months{}, nil, "202612")
	assert.True(t, unchained.ClosingBalance.Equal(dec.MustParse("500")), "each year starts from its own opening balance: %s", unchained.ClosingBalance)
}
