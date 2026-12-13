package settlements

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

func TestFormatDecimal(t *testing.T) {
	t.Parallel()
	m := dec.MustParse
	cases := []struct{ got, want string }{
		{FormatDecimal(m("-0.00000001")), "-1e-8"},
		{FormatDecimal(m("0.0000001")), "1e-7"},
		{FormatDecimal(m("0.000001")), "0.000001"},
		{FormatDecimal(m("123456789012345678901")), "123456789012345678901"},
		{FormatDecimal(m("1234567890123456789012.5")), "1.2345678901234567890125e+21"},
		{FormatDecimal(m("-4.700000")), "-4.7"},
		{FormatDecimal(m("0")), "0"},
		{FormatDecimal(Divide(m("1"), m("3"))), "0.33333333333333333333"},
		{FormatDecimal(Divide(m("2"), m("3"))), "0.66666666666666666667"},
		{FormatDecimal(Divide(m("-2"), m("3"))), "-0.66666666666666666667"},
		{FixedString(m("-0.001"), 2), "-0.00"},
		{FixedString(m("0.005"), 2), "0.01"},
		{FixedString(m("-0.005"), 2), "-0.01"},
		{FixedString(m("-150.4"), 2), "-150.40"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, c.got, "got %s, want %s", c.got, c.want)
	}
	assert.Equal(t, 1, FractionDigits(m("-4.700000")), "fraction digits")
	assert.Equal(t, 10, FractionDigits(m("-1.5e-9")), "fraction digits")
	assert.Equal(t, 0, FractionDigits(m("12")), "fraction digits")
}

func TestDividePrecision(t *testing.T) {
	t.Parallel()
	got := Divide(decimal.Zero, decimal.NewFromInt(7))
	assert.True(t, got.IsZero(), "zero dividend = %s", got)
	third := Divide(decimal.NewFromInt(1), decimal.NewFromInt(3))
	assert.Equal(t, "0.33333333333333333333", third.String(), "1/3 = %s", third)
	big := Divide(decimal.RequireFromString("123456789012345678901234567890"), decimal.NewFromInt(3))
	assert.LessOrEqual(t, big.NumDigits(), 20, "big quotient digits = %d (%s)", big.NumDigits(), big)
	small := Divide(decimal.RequireFromString("0.000000001"), decimal.NewFromInt(7))
	assert.False(t, small.IsZero(), "tiny quotient must not round to zero at stored precision")
	twoThirds := Divide(decimal.NewFromInt(2), decimal.NewFromInt(3))
	assert.Equal(t, 0, twoThirds.Cmp(decimal.RequireFromString("0.66666666666666666667")), "2/3 = %s", twoThirds)
}
