package plural

import "testing"

func TestPluralize(t *testing.T) {
	cases := map[int]string{
		0: "mieszkań", 1: "mieszkanie", 2: "mieszkania", 4: "mieszkania", 5: "mieszkań",
		11: "mieszkań", 12: "mieszkań", 14: "mieszkań", 21: "mieszkań", 22: "mieszkania",
		24: "mieszkania", 25: "mieszkań", 112: "mieszkań", 122: "mieszkania",
	}
	for count, want := range cases {
		if got := Pluralize(count, Apartment); got != want {
			t.Errorf("Pluralize(%d) = %s, want %s", count, got, want)
		}
	}
	if Pluralize(0, HOAAccusative) != "wspólnot" || Pluralize(3, HOAAccusative) != "wspólnoty" {
		t.Error("other nouns")
	}
	if got := FormatCount(23, Apartment); got != "23 mieszkania" {
		t.Errorf("FormatCount = %s", got)
	}
}
