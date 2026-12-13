package usecase

import (
	"errors"
	"math"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/dec"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

var errUnstorable = errors.New("value cannot be stored")

// storedDecimal converts a parsed amount to the value the database stores,
// rounded to the column scale (half away from zero).
func storedDecimal(value decimal.Decimal) decimal.Decimal {
	return value.Round(dec.DBScale)
}

// storedMonths converts parsed monthly amounts to stored ones.
func storedMonths(values []decimal.Decimal) (sharedpayments.Months, error) {
	var months sharedpayments.Months
	if len(values) != sharedpayments.MonthsInYear {
		return months, errUnstorable
	}
	for i, value := range values {
		months[i] = storedDecimal(value)
	}
	return months, nil
}

// monthsArray reads stored monthly amounts as the fixed-size array the
// validators use.
func monthsArray(months sharedpayments.Months) [sharedpayments.MonthsInYear]decimal.Decimal {
	var values [sharedpayments.MonthsInYear]decimal.Decimal
	copy(values[:], months[:])
	return values
}

// int32Number converts a parsed line or year number to the stored integer.
func int32Number(value int) (int32, error) {
	if value < math.MinInt32 || value > math.MaxInt32 {
		return 0, errUnstorable
	}
	return int32(value), nil // range checked above
}

// dateTime converts a parsed date to the stored timestamp.
func dateTime(value *isotime.Time) (time.Time, error) {
	if value == nil {
		return time.Time{}, errUnstorable
	}
	return time.Time(*value), nil
}

// strPtr is the nullable text of an empty-or-value file field.
func strPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// timePtr is a nullable WMB date of a result as a timestamp.
func timePtr(value *isotime.Time) *time.Time {
	if value == nil {
		return nil
	}
	converted := time.Time(*value)
	return &converted
}
