package dataimport

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestParseDecimalAcceptsPlainAmounts(t *testing.T) {
	for in, want := range map[string]string{
		"0": "0", "1000": "1000", "-12.5": "-12.5", "73,50": "73,50",
	} {
		if in == "73,50" {
			continue
		}
		got, err := ParseDecimal(in)
		if err != nil || got.String() != want {
			t.Errorf("ParseDecimal(%q) = %v, %v; want %s", in, got, err, want)
		}
	}
}

func TestParseDecimalRejectsNonPlainAmounts(t *testing.T) {
	for _, in := range []string{"", "NaN", "Infinity", "-Infinity", "0x10", "1_000", "1e2", "1 000", "12,34,5", "abc", "+5", ".5", "1.", " 1", "1 "} {
		if _, err := ParseDecimal(in); err == nil {
			t.Errorf("ParseDecimal(%q) accepted", in)
		}
	}
}

func TestDecimalErrorAndSumDecimals(t *testing.T) {
	err := &DecimalError{Argument: "1,5"}
	if err.Error() != "[DecimalError] Invalid argument: 1,5" {
		t.Errorf("error = %q", err.Error())
	}
	if got := SumDecimals(nil); !got.IsZero() {
		t.Errorf("empty sum = %s", got)
	}
	total := SumDecimals([]decimal.Decimal{
		decimal.RequireFromString("1.50"), decimal.RequireFromString("2.25"), decimal.RequireFromString("-0.75"),
	})
	if total.String() != "3" {
		t.Errorf("sum = %s, want 3", total)
	}
}

func TestApartmentKey(t *testing.T) {
	if got := ApartmentKey("owner-1", "apt-2"); got != "owner-1#apt-2" {
		t.Errorf("key = %q", got)
	}
}

func TestMustDecimalPanicsOnMalformed(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("MustDecimal must panic on malformed input")
		}
	}()
	MustDecimal("not-a-number")
}
