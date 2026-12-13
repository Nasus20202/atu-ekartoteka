package payments

import (
	"strconv"
	"strings"
)

// Supported range of the payment year in an address.
const (
	MinPaymentYear = 1900
	MaxPaymentYear = 2100
)

// ParsePaymentYear reads the year segment of an address; false when it is not a year in range.
func ParsePaymentYear(year string) (int, bool) {
	parsed, err := strconv.Atoi(strings.TrimSpace(year))
	if err != nil || parsed < MinPaymentYear || parsed > MaxPaymentYear {
		return 0, false
	}
	return parsed, true
}
