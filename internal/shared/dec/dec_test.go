package dec

import (
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStringForm(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"12.3400": "12.34", "100.0725": "100.0725", "0.0000": "0", "-954.3300": "-954.33",
		"50.5": "50.5", "3": "3", "12.3456789": "12.3456789", "1000000.0000": "1000000",
		"0.0001": "0.0001", "-0.5000": "-0.5",
	}
	for in, want := range cases {
		got := MustParse(in).String()
		assert.Equal(t, want, got, "String(%s) = %s, want %s", in, got, want)
		out, err := json.Marshal(MustParse(in))
		require.NoError(t, err, "JSON(%s) = %s (%v), want %q", in, out, err, want)
		assert.Equal(t, `"`+want+`"`, string(out), "JSON(%s) = %s (%v), want %q", in, out, err, want)
	}
}

func TestToFixed(t *testing.T) {
	t.Parallel()
	got := decimal.NewFromFloat(12.34).StringFixed(2)
	assert.Equal(t, "12.34", got, "number: %s", got)
	got = MustParse("12.3400").StringFixed(4)
	assert.Equal(t, "12.3400", got, "string: %s", got)
	got = MustParse("100.0725").StringFixed(4)
	assert.Equal(t, "100.0725", got, "round trip: %s", got)
}

func TestIsZero(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]bool{"0.0000": true, "0": true, "0.0001": false} {
		got := IsZero(MustParse(in))
		assert.Equal(t, want, got, "IsZero(%s) = %v", in, got)
	}
}

func TestEqualsStored(t *testing.T) {
	t.Parallel()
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
		got := EqualsStored(MustParse(c.stored), MustParse(c.incoming))
		assert.Equal(t, c.want, got, "EqualsStored(%s, %s) = %v", c.stored, c.incoming, got)
	}
}

func TestSum(t *testing.T) {
	t.Parallel()
	got := Sum().StringFixed(4)
	assert.Equal(t, "0.0000", got, "empty: %s", got)
	got = Sum(decimal.NewFromFloat(1.25), MustParse("2.5000"), decimal.NewFromInt(3)).StringFixed(4)
	assert.Equal(t, "6.7500", got, "mixed: %s", got)
	got = Sum(MustParse("0.1"), MustParse("0.2"), MustParse("0.3")).StringFixed(1)
	assert.Equal(t, "0.6", got, "precision: %s", got)
}
