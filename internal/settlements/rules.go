package settlements

import (
	"regexp"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/period"
)

// Tolerances of the text file import (NAL_AMOUNT_TOLERANCE and
// CROSS_CHARGES_TOLERANCE).
var (
	AmountTolerance       = decimal.RequireFromString("0.01")
	CrossChargesTolerance = decimal.RequireFromString("0.05")
)

// IsWithinTolerance reports values equal up to the tolerance.
func IsWithinTolerance(actual, expected, tolerance decimal.Decimal) bool {
	return actual.Sub(expected).Abs().LessThanOrEqual(tolerance)
}

const december = "12"

var (
	settlementBasis = regexp.MustCompile(`^wyrównanie zalicz\pL* `)
	one             = decimal.NewFromInt(1)
)

// IsAllocationShaped reports a charge booked as the yearly allocation: in
// December with a unit price of 1.
func IsAllocationShaped(charge ChargeRow) bool {
	return strings.HasSuffix(charge.Period, december) && charge.UnitPrice.Equal(one)
}

// AllocationPeriod is the December of the year a period ends in.
func AllocationPeriod(periodTo string) string {
	return firstRunes(periodTo, yearLength) + december
}

// BasisChargeNames are the charge names that make up an annual basis: its
// own, and for a settlement of advances also the advance, e.g. "Zaliczka CW".
func BasisChargeNames(basis string) map[string]bool {
	name := ComparableText(basis)
	return map[string]bool{name: true, settlementBasis.ReplaceAllLiteralString(name, "zaliczka "): true}
}

// IsoToPeriod turns "2022-09-30" into "202209".
func IsoToPeriod(date string) string {
	return strings.Replace(firstRunes(date, 7), "-", "", 1)
}

// MonthsBetween lists the charge periods of the months from one day to
// another.
func MonthsBetween(from, to string) []string {
	return period.Between(IsoToPeriod(from), IsoToPeriod(to))
}

func firstRunes(value string, n int) string {
	runes := []rune(value)
	return string(runes[:min(n, len(runes))])
}
