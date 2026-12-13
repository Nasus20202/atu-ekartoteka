package dec

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
)

func TestStringForm(t *testing.T) {
	cases := map[string]string{
		"12.3400": "12.34", "100.0725": "100.0725", "0.0000": "0", "-954.3300": "-954.33",
		"50.5": "50.5", "3": "3", "12.3456789": "12.3456789", "1000000.0000": "1000000",
		"0.0001": "0.0001", "-0.5000": "-0.5",
	}
	for in, want := range cases {
		if got := MustParse(in).String(); got != want {
			t.Errorf("String(%s) = %s, want %s", in, got, want)
		}
		out, err := json.Marshal(MustParse(in))
		if err != nil || string(out) != `"`+want+`"` {
			t.Errorf("JSON(%s) = %s (%v), want %q", in, out, err, want)
		}
	}
}

func TestToFixed(t *testing.T) {
	if got := decimal.NewFromFloat(12.34).StringFixed(2); got != "12.34" {
		t.Errorf("number: %s", got)
	}
	if got := MustParse("12.3400").StringFixed(4); got != "12.3400" {
		t.Errorf("string: %s", got)
	}
	if got := MustParse("100.0725").StringFixed(4); got != "100.0725" {
		t.Errorf("round trip: %s", got)
	}
}

func TestIsZero(t *testing.T) {
	for in, want := range map[string]bool{"0.0000": true, "0": true, "0.0001": false} {
		if got := IsZero(MustParse(in)); got != want {
			t.Errorf("IsZero(%s) = %v", in, got)
		}
	}
}

func TestEqualsStored(t *testing.T) {
	cases := []struct {
		stored, incoming string
		want             bool
	}{
		{"12.3400", "12.34", true},
		{"-132.5805", "-132.580542", true},
		{"10.1237", "10.123650", true},
		{"-10.1237", "-10.123650", true},
		{"10.1234", "10.1236", false},
		{"1.2345", "1.23454", true},
		{"1.5", "1.50001", true},
		{"2", "2.00004", true},
	}
	for _, c := range cases {
		if got := EqualsStored(MustParse(c.stored), MustParse(c.incoming)); got != c.want {
			t.Errorf("EqualsStored(%s, %s) = %v", c.stored, c.incoming, got)
		}
	}
}

func TestSum(t *testing.T) {
	if got := Sum().StringFixed(4); got != "0.0000" {
		t.Errorf("empty: %s", got)
	}
	if got := Sum(decimal.NewFromFloat(1.25), MustParse("2.5000"), decimal.NewFromInt(3)).StringFixed(4); got != "6.7500" {
		t.Errorf("mixed: %s", got)
	}
	if got := Sum(MustParse("0.1"), MustParse("0.2"), MustParse("0.3")).StringFixed(1); got != "0.6" {
		t.Errorf("precision: %s", got)
	}
}
