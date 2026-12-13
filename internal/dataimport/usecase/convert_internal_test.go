package usecase

import (
	"math"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func TestConversionHelpers(t *testing.T) {
	t.Parallel()
	got, err := int32Number(2025)
	require.NoError(t, err, "int32Number ok = %d %v", got, err)
	assert.Equal(t, int32(2025), got, "int32Number ok = %d %v", got, err)
	_, err = int32Number(math.MaxInt32 + 1)
	require.Error(t, err, "int32Number overflow must fail")
	_, err = int32Number(math.MinInt32 - 1)
	require.Error(t, err, "int32Number underflow must fail")

	when := isotime.Time(time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC))
	converted, err := dateTime(&when)
	require.NoError(t, err, "dateTime = %v %v", converted, err)
	assert.Equal(t, 2025, converted.Year(), "dateTime = %v %v", converted, err)
	_, err = dateTime(nil)
	require.Error(t, err, "nil date must fail")

	assert.Nil(t, strPtr(""), "empty string must become nil")
	got2 := strPtr("x")
	assert.NotNil(t, got2, "strPtr = %v", got2)
	assert.Equal(t, "x", *got2, "strPtr = %v", got2)
	assert.Nil(t, timePtr(nil), "nil time must stay nil")
	got22 := timePtr(&when)
	assert.NotNil(t, got22, "timePtr = %v", got22)
	assert.True(t, got22.Equal(time.Time(when)), "timePtr = %v", got22)
	got222 := storedDecimal(decimal.RequireFromString("1.234567"))
	assert.Equal(t, "1.2346", got222.String(), "storedDecimal rounding = %s", got222)
}

func TestStoredMonthsValidation(t *testing.T) {
	t.Parallel()
	var full sharedpayments.Months
	for i := range full {
		full[i] = decimal.RequireFromString("1.5")
	}
	months, err := storedMonths(full[:])
	require.NoError(t, err, "storedMonths = %v %v", months, err)
	assert.Equal(t, "1.5", months[0].String(), "storedMonths = %v %v", months, err)
	_, err = storedMonths(full[:6])
	require.Error(t, err, "short months must fail")
	array := monthsArray(full)
	assert.Equal(t, "1.5", array[11].String(), "monthsArray = %v", array)
}

func TestChangedHelpers(t *testing.T) {
	t.Parallel()
	text := "a"
	assert.False(t, strPtrChanged(nil, ""), "nil vs empty must not be a change")
	assert.True(t, strPtrChanged(&text, ""), "value vs empty must be a change")
	assert.False(t, strPtrChanged(&text, "a"), "same value must not be a change")
	assert.True(t, strPtrChanged(nil, "a"), "nil vs value must be a change")

	when := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	later := when.Add(24 * time.Hour)
	assert.False(t, timePtrChanged(nil, nil), "both nil must not be a change")
	assert.True(t, timePtrChanged(nil, &when), "one nil must be a change")
	assert.True(t, timePtrChanged(&when, nil), "one nil must be a change")
	assert.False(t, timePtrChanged(&when, &when), "same time must not be a change")
	assert.True(t, timePtrChanged(&when, &later), "different time must be a change")

	assert.True(t, floatPtrChanged(nil, 0), "nil float vs 0 must be a change")
	f := 1.5
	assert.False(t, floatPtrChanged(&f, 1.5), "same float must not be a change")
}

func TestMonthsChangedAndJoinLines(t *testing.T) {
	t.Parallel()
	var a, b sharedpayments.Months
	for i := range a {
		a[i] = decimal.RequireFromString("100")
		b[i] = decimal.RequireFromString("100.00")
	}
	assert.False(t, monthsChanged(a, b), "equal at stored scale must not be a change")
	b[5] = decimal.RequireFromString("101")
	assert.True(t, monthsChanged(a, b), "differing month must be a change")

	assert.Nil(t, joinLines(nil), "no lines must give nil")
	assert.Nil(t, joinLines([]string{}), "no lines must give nil")
	got := joinLines([]string{"a", "b"})
	assert.NotNil(t, got, "joinLines = %v", got)
	assert.Equal(t, "a\nb", *got, "joinLines = %v", got)
}

func TestStartOfUTCDay(t *testing.T) {
	t.Parallel()
	when := time.Date(2026, 3, 15, 23, 59, 59, 0, time.FixedZone("X", 2*3600))
	got := startOfUTCDay(when)
	assert.Equal(t, 0, got.Hour(), "startOfUTCDay = %v", got)
	assert.Equal(t, time.UTC, got.Location(), "startOfUTCDay = %v", got)
}
