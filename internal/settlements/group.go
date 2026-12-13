package settlements

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }

// containsWord reports whether the word occurs with no letter or digit right
// before or after it.
func containsWord(text, word string) bool {
	if word == "" {
		return false
	}
	for from := 0; from <= len(text); {
		at := strings.Index(text[from:], word)
		if at == -1 {
			return false
		}
		at += from
		before, _ := utf8.DecodeLastRuneInString(text[:at])
		after, _ := utf8.DecodeRuneInString(text[at+len(word):])
		joinedBefore := at > 0 && isWordRune(before)
		joinedAfter := at+len(word) < len(text) && isWordRune(after)
		if !joinedBefore && !joinedAfter {
			return true
		}
		from = at + 1
	}
	return false
}

// GroupByCode is the utility of a printed name: the one code of the
// settlement's summary rows that it contains as a separate word. It returns
// false when the name contains none or several.
func GroupByCode(name string, codes []string) (string, bool) {
	seen := map[string]bool{}
	var found []string
	for _, code := range codes {
		if seen[code] {
			continue
		}
		seen[code] = true
		if containsWord(name, code) {
			found = append(found, code)
		}
	}
	if len(found) == 1 {
		return found[0], true
	}
	return "", false
}

// InGroup reports whether the name belongs to the code.
func InGroup(name string, codes []string, code string) bool {
	got, ok := GroupByCode(name, codes)
	return ok && got == code
}

var bracketed = regexp.MustCompile(`\(` + SpaceClass + `*([^()]+?)` + SpaceClass + `*\)`)

// UnitReading is the part of a meter reading that tells a unit.
type UnitReading struct {
	Device string
	Unit   string
}

// UtilityUnit is the unit of a utility: from its meter, else from brackets in
// a line name. It returns false when neither tells one.
func UtilityUnit(code string, codes []string, readings []UnitReading, lineNames []string) (string, bool) {
	for _, r := range readings {
		if InGroup(r.Device, codes, code) {
			return r.Unit, true
		}
	}
	for _, name := range lineNames {
		match := bracketed.FindStringSubmatch(name)
		if match != nil && match[1] != "" && InGroup(name, codes, code) {
			return match[1], true
		}
	}
	return "", false
}
