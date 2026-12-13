package settlements

import (
	"math/big"
	"strconv"
	"strings"

	"github.com/shopspring/decimal"
)

// Money arithmetic keeps 20 significant digits, matching the precision the
// stored amounts were rounded with; values outside 1e-7 to 1e21 are written
// in exponential notation.
const (
	significantDigits = 20
	expNotationMin    = -7
	expNotationMax    = 21
)

var ten = big.NewInt(10)

// roundSignificant rounds to significantDigits significant digits.
func roundSignificant(d decimal.Decimal) decimal.Decimal {
	if d.NumDigits() <= significantDigits {
		return d
	}
	return d.Round(-(d.Exponent() + digitCount(d) - significantDigits))
}

// digitCount is the number of digits of the coefficient.
func digitCount(d decimal.Decimal) int32 {
	var n int32
	for c := d.Abs().Coefficient(); c.Sign() > 0; c.Quo(c, ten) {
		n++
	}
	return max(n, 1)
}

// Divide divides to significantDigits significant digits, the precision the
// stored coefficient is rounded from. The divisor must not be zero.
func Divide(a, b decimal.Decimal) decimal.Decimal {
	if a.IsZero() {
		return decimal.Zero
	}
	q, _ := a.QuoRem(b, significantDigits+2-magnitude(a)+magnitude(b))
	return roundSignificant(q)
}

// magnitude is the exponent of the leading digit.
func magnitude(d decimal.Decimal) int32 {
	return d.Exponent() + digitCount(d) - 1
}

// FractionDigits is the number of digits after the point once trailing
// zeros are dropped.
func FractionDigits(d decimal.Decimal) int {
	_, fraction, found := strings.Cut(d.String(), ".")
	if !found {
		return 0
	}
	return len(fraction)
}

// FormatDecimal writes an amount plainly, switching to exponential notation
// outside the range above.
func FormatDecimal(d decimal.Decimal) string {
	if d.IsZero() {
		return "0"
	}
	plain := d.String()
	e := magnitude(d)
	if e > expNotationMin && e < expNotationMax {
		return plain
	}
	digits := strings.TrimRight(d.Abs().Coefficient().String(), "0")
	mantissa := digits[:1]
	if len(digits) > 1 {
		mantissa += "." + digits[1:]
	}
	sign := ""
	if d.Sign() < 0 {
		sign = "-"
	}
	exp := strconv.Itoa(int(e))
	if e > 0 {
		exp = "+" + exp
	}
	return sign + mantissa + "e" + exp
}

// FixedString formats an amount with the given number of decimal places,
// rounded half away from zero; a negative value that rounds to zero keeps
// its sign.
func FixedString(d decimal.Decimal, places int32) string {
	rounded := d.Round(places)
	fixed := rounded.StringFixed(places)
	if d.Sign() < 0 && rounded.IsZero() {
		return "-" + fixed
	}
	return fixed
}
