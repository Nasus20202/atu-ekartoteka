// Package dec holds the money helpers; values are shopspring decimals and
// their String and JSON forms are plain decimal strings.
package dec

import "github.com/shopspring/decimal"

// DBScale is the scale of every numeric(14, 4) column.
const DBScale = 4

// MustParse reads a decimal string, panicking on a malformed one; for
// constants and tests.
func MustParse(value string) decimal.Decimal {
	return decimal.RequireFromString(value)
}

// IsZero reports a zero amount at any scale.
func IsZero(value decimal.Decimal) bool {
	return value.IsZero()
}

// EqualsStored compares an incoming value as PostgreSQL would store it
// (rounded half away from zero to the column scale).
func EqualsStored(stored, incoming decimal.Decimal) bool {
	return stored.Equal(incoming.Round(DBScale))
}

// Sum adds the values; an empty list is zero.
func Sum(values ...decimal.Decimal) decimal.Decimal {
	total := decimal.Zero
	for _, value := range values {
		total = total.Add(value)
	}
	return total
}
