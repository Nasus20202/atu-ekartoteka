package dataimport

import (
	"fmt"
	"regexp"

	"github.com/shopspring/decimal"
)

// amountPattern is the only amount shape the legacy exports may carry: an
// optional minus, digits, and an optional fraction. The file's comma is
// converted to a point before this check.
var amountPattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// DecimalError reports an amount the parser cannot read. Its text reaches
// the admin inside "Błąd transakcji: ...".
type DecimalError struct{ Argument string }

func (e *DecimalError) Error() string { return "[DecimalError] Invalid argument: " + e.Argument }

// ParseDecimal reads a plain decimal amount matching amountPattern.
// Exponents, "NaN", "Infinity", radix literals and grouping are rejected.
func ParseDecimal(s string) (decimal.Decimal, error) {
	if !amountPattern.MatchString(s) {
		return decimal.Decimal{}, &DecimalError{Argument: s}
	}
	value, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Decimal{}, &DecimalError{Argument: s}
	}
	return value, nil
}

// MustDecimal parses a constant or a test value, panicking on malformed input.
func MustDecimal(s string) decimal.Decimal {
	value, err := ParseDecimal(s)
	if err != nil {
		panic(fmt.Sprintf("invalid amount %q", s))
	}
	return value
}

// SumDecimals adds the values in order; an empty list is zero.
func SumDecimals(values []decimal.Decimal) decimal.Decimal {
	total := decimal.Zero
	for _, value := range values {
		total = total.Add(value)
	}
	return total
}
