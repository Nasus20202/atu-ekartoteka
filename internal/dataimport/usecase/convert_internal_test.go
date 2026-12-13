package usecase

import (
	"math"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
	sharedpayments "github.com/nasus20202/atu-ekartoteka/internal/shared/payments"
)

func TestConversionHelpers(t *testing.T) {
	if got, err := int32Number(2025); err != nil || got != 2025 {
		t.Errorf("int32Number ok = %d %v", got, err)
	}
	if _, err := int32Number(math.MaxInt32 + 1); err == nil {
		t.Error("int32Number overflow must fail")
	}
	if _, err := int32Number(math.MinInt32 - 1); err == nil {
		t.Error("int32Number underflow must fail")
	}

	when := isotime.Time(time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC))
	converted, err := dateTime(&when)
	if err != nil || converted.Year() != 2025 {
		t.Errorf("dateTime = %v %v", converted, err)
	}
	if _, err := dateTime(nil); err == nil {
		t.Error("nil date must fail")
	}

	if strPtr("") != nil {
		t.Error("empty string must become nil")
	}
	if got := strPtr("x"); got == nil || *got != "x" {
		t.Errorf("strPtr = %v", got)
	}
	if timePtr(nil) != nil {
		t.Error("nil time must stay nil")
	}
	if got := timePtr(&when); got == nil || !got.Equal(time.Time(when)) {
		t.Errorf("timePtr = %v", got)
	}
	if got := storedDecimal(decimal.RequireFromString("1.234567")); got.String() != "1.2346" {
		t.Errorf("storedDecimal rounding = %s", got)
	}
}

func TestStoredMonthsValidation(t *testing.T) {
	var full sharedpayments.Months
	for i := range full {
		full[i] = decimal.RequireFromString("1.5")
	}
	months, err := storedMonths(full[:])
	if err != nil || months[0].String() != "1.5" {
		t.Errorf("storedMonths = %v %v", months, err)
	}
	if _, err := storedMonths(full[:6]); err == nil {
		t.Error("short months must fail")
	}
	array := monthsArray(full)
	if array[11].String() != "1.5" {
		t.Errorf("monthsArray = %v", array)
	}
}

func TestChangedHelpers(t *testing.T) {
	text := "a"
	if strPtrChanged(nil, "") {
		t.Error("nil vs empty must not be a change")
	}
	if !strPtrChanged(&text, "") {
		t.Error("value vs empty must be a change")
	}
	if strPtrChanged(&text, "a") {
		t.Error("same value must not be a change")
	}
	if !strPtrChanged(nil, "a") {
		t.Error("nil vs value must be a change")
	}

	when := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
	later := when.Add(24 * time.Hour)
	if timePtrChanged(nil, nil) {
		t.Error("both nil must not be a change")
	}
	if !timePtrChanged(nil, &when) || !timePtrChanged(&when, nil) {
		t.Error("one nil must be a change")
	}
	if timePtrChanged(&when, &when) {
		t.Error("same time must not be a change")
	}
	if !timePtrChanged(&when, &later) {
		t.Error("different time must be a change")
	}

	if floatPtrChanged(nil, 0) != true {
		t.Error("nil float vs 0 must be a change")
	}
	f := 1.5
	if floatPtrChanged(&f, 1.5) {
		t.Error("same float must not be a change")
	}
}

func TestMonthsChangedAndJoinLines(t *testing.T) {
	var a, b sharedpayments.Months
	for i := range a {
		a[i] = decimal.RequireFromString("100")
		b[i] = decimal.RequireFromString("100.00")
	}
	if monthsChanged(a, b) {
		t.Error("equal at stored scale must not be a change")
	}
	b[5] = decimal.RequireFromString("101")
	if !monthsChanged(a, b) {
		t.Error("differing month must be a change")
	}

	if joinLines(nil) != nil || joinLines([]string{}) != nil {
		t.Error("no lines must give nil")
	}
	if got := joinLines([]string{"a", "b"}); got == nil || *got != "a\nb" {
		t.Errorf("joinLines = %v", got)
	}
}

func TestStartOfUTCDay(t *testing.T) {
	when := time.Date(2026, 3, 15, 23, 59, 59, 0, time.FixedZone("X", 2*3600))
	got := startOfUTCDay(when)
	if got.Hour() != 0 || got.Location() != time.UTC {
		t.Errorf("startOfUTCDay = %v", got)
	}
}
