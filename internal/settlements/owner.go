package settlements

import (
	"regexp"
	"strings"
)

// annotations are what the legacy system appends to a name to tell records
// apart.
var annotations = []*regexp.Regexp{
	regexp.MustCompile(`^[#@]`),
	regexp.MustCompile(`^\pL$`),
	regexp.MustCompile(`^(\pL+\d[\pL\d]*|\d+\pL+)$`),
	regexp.MustCompile(`^\d+([,;/+]\d+)*[,;]?$`),
	regexp.MustCompile(`^-$`),
}

func isAnnotation(token string) bool {
	for _, pattern := range annotations {
		if pattern.MatchString(token) {
			return true
		}
	}
	return false
}

// DiffersByAnnotation reports two different names that differ only in
// trailing annotations.
func DiffersByAnnotation(first, second string) bool {
	a := strings.Split(ComparableText(first), " ")
	b := strings.Split(ComparableText(second), " ")
	shared := 0
	for shared < len(a) && shared < len(b) && a[shared] == b[shared] {
		shared++
	}
	rest := append(append([]string{}, a[shared:]...), b[shared:]...)
	if shared == 0 || len(rest) == 0 {
		return false
	}
	for _, token := range rest {
		if !isAnnotation(token) {
			return false
		}
	}
	return true
}

// OwnerMatchStatus is how a printed owner was matched.
type OwnerMatchStatus string

// Owner match statuses.
const (
	OwnerExact      OwnerMatchStatus = "exact"
	OwnerAnnotation OwnerMatchStatus = "annotation"
	OwnerNone       OwnerMatchStatus = "none"
	OwnerAmbiguous  OwnerMatchStatus = "ambiguous"
)

// OwnerMatch is the result of MatchOwner; Index is the chosen candidate for
// the exact and annotation statuses and -1 otherwise.
type OwnerMatch struct {
	Status OwnerMatchStatus
	Index  int
}

// MatchOwner picks the one apartment record of the printed owner among the
// owners of the candidates (nil for a record without an owner); it never
// guesses.
func MatchOwner(printedOwner string, owners []*string) OwnerMatch {
	printed := ComparableText(printedOwner)
	var exact, annotated []int
	for i, owner := range owners {
		if owner != nil && ComparableText(*owner) == printed {
			exact = append(exact, i)
		}
	}
	matches, status := exact, OwnerExact
	if len(exact) == 0 {
		for i, owner := range owners {
			if owner != nil && DiffersByAnnotation(*owner, printedOwner) {
				annotated = append(annotated, i)
			}
		}
		matches, status = annotated, OwnerAnnotation
	}
	switch {
	case len(matches) > 1:
		return OwnerMatch{Status: OwnerAmbiguous, Index: -1}
	case len(matches) == 0:
		return OwnerMatch{Status: OwnerNone, Index: -1}
	default:
		return OwnerMatch{Status: status, Index: matches[0]}
	}
}
