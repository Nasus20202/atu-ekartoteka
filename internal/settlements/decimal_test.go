package settlements

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
)

func TestFormatDecimal(t *testing.T) {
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
		if c.got != c.want {
			t.Errorf("got %s, want %s", c.got, c.want)
		}
	}
	if FractionDigits(m("-4.700000")) != 1 || FractionDigits(m("-1.5e-9")) != 10 || FractionDigits(m("12")) != 0 {
		t.Error("fraction digits")
	}
}

func TestDividePrecision(t *testing.T) {
	if got := Divide(decimal.Zero, decimal.NewFromInt(7)); !got.IsZero() {
		t.Errorf("zero dividend = %s", got)
	}
	third := Divide(decimal.NewFromInt(1), decimal.NewFromInt(3))
	if third.String() != "0.33333333333333333333" {
		t.Errorf("1/3 = %s", third)
	}
	big := Divide(decimal.RequireFromString("123456789012345678901234567890"), decimal.NewFromInt(3))
	if big.NumDigits() > 20 {
		t.Errorf("big quotient digits = %d (%s)", big.NumDigits(), big)
	}
	small := Divide(decimal.RequireFromString("0.000000001"), decimal.NewFromInt(7))
	if small.IsZero() {
		t.Error("tiny quotient must not round to zero at stored precision")
	}
	twoThirds := Divide(decimal.NewFromInt(2), decimal.NewFromInt(3))
	if twoThirds.Cmp(decimal.RequireFromString("0.66666666666666666667")) != 0 {
		t.Errorf("2/3 = %s", twoThirds)
	}
}
