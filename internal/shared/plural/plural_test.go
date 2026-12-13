package plural

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPluralize(t *testing.T) {
	t.Parallel()
	cases := map[int]string{
		0: "mieszkań", 1: "mieszkanie", 2: "mieszkania", 4: "mieszkania", 5: "mieszkań",
		11: "mieszkań", 12: "mieszkań", 14: "mieszkań", 21: "mieszkań", 22: "mieszkania",
		24: "mieszkania", 25: "mieszkań", 112: "mieszkań", 122: "mieszkania",
	}
	for count, want := range cases {
		got := Pluralize(count, Apartment)
		assert.Equal(t, want, got, "Pluralize(%d) = %s, want %s", count, got, want)
	}
	assert.Equal(t, "wspólnot", Pluralize(0, HOAAccusative), "other nouns")
	assert.Equal(t, "wspólnoty", Pluralize(3, HOAAccusative), "other nouns")
	got := FormatCount(23, Apartment)
	assert.Equal(t, "23 mieszkania", got, "FormatCount = %s", got)
}
