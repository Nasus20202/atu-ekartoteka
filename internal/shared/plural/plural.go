// Package plural chooses Polish plural forms.
package plural

import "strconv"

// Forms are the three Polish plural forms of a noun.
type Forms struct{ One, Few, Many string }

const (
	fewMinLastDigit = 2
	fewMaxLastDigit = 4
	teensMin        = 12
	teensMax        = 14
)

// Nouns counted in messages.
var (
	Apartment     = Forms{One: "mieszkanie", Few: "mieszkania", Many: "mieszkań"}
	Charge        = Forms{One: "naliczenie", Few: "naliczenia", Many: "naliczeń"}
	HOAAccusative = Forms{One: "wspólnotę", Few: "wspólnoty", Many: "wspólnot"}
	Item          = Forms{One: "pozycja", Few: "pozycje", Many: "pozycji"}
)

// Pluralize returns the form that matches the count.
func Pluralize(count int, forms Forms) string {
	if count == 1 {
		return forms.One
	}
	lastDigit := count % 10
	lastTwoDigits := count % 100
	isFew := lastDigit >= fewMinLastDigit && lastDigit <= fewMaxLastDigit &&
		(lastTwoDigits < teensMin || lastTwoDigits > teensMax)
	if isFew {
		return forms.Few
	}
	return forms.Many
}

// FormatCount prefixes the form with the count.
func FormatCount(count int, forms Forms) string {
	return strconv.Itoa(count) + " " + Pluralize(count, forms)
}
