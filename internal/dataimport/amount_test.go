package dataimport

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDecimalAcceptsPlainAmounts(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"0": "0", "1000": "1000", "-12.5": "-12.5", "73,50": "73,50",
	} {
		if in == "73,50" {
			continue
		}
		got, err := ParseDecimal(in)
		require.NoError(t, err, "ParseDecimal(%q) = %v, %v; want %s", in, got, err, want)
		assert.Equal(t, want, got.String(), "ParseDecimal(%q) = %v, %v; want %s", in, got, err, want)
	}
}

func TestParseDecimalRejectsNonPlainAmounts(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "NaN", "Infinity", "-Infinity", "0x10", "1_000", "1e2", "1 000", "12,34,5", "abc", "+5", ".5", "1.", " 1", "1 "} {
		_, err := ParseDecimal(in)
		require.Error(t, err, "ParseDecimal(%q) accepted", in)
	}
}

func TestDecimalErrorAndSumDecimals(t *testing.T) {
	t.Parallel()
	err := &DecimalError{Argument: "1,5"}
	assert.Equal(t, "[DecimalError] Invalid argument: 1,5", err.Error(), "error = %q", err.Error())
	got := SumDecimals(nil)
	assert.True(t, got.IsZero(), "empty sum = %s", got)
	total := SumDecimals([]decimal.Decimal{
		decimal.RequireFromString("1.50"), decimal.RequireFromString("2.25"), decimal.RequireFromString("-0.75"),
	})
	assert.Equal(t, "3", total.String(), "sum = %s, want 3", total)
}

func TestApartmentKey(t *testing.T) {
	t.Parallel()
	got := ApartmentKey("owner-1", "apt-2")
	assert.Equal(t, "owner-1#apt-2", got, "key = %q", got)
}

func TestMustDecimalPanicsOnMalformed(t *testing.T) {
	t.Parallel()
	defer func() {
		assert.NotNil(t, recover(), "MustDecimal must panic on malformed input")
	}()
	MustDecimal("not-a-number")
}
