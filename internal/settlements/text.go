package settlements

import (
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var polishLower = cases.Lower(language.Polish)

// SpaceClass is the white-space class for printed-text patterns: Go's \s is
// ASCII-only, while printouts separate columns with NBSP and other unicode
// spaces. U+FEFF and U+0085 are deliberately not included.
const SpaceClass = `[\s\x{00A0}\x{1680}\x{2000}-\x{200A}\x{2028}\x{2029}\x{202F}\x{205F}\x{3000}]`

// CollapseSpaces trims and joins runs of white space with one space.
func CollapseSpaces(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

// ComparableText is a name as it is compared: spacing and letter case carry
// no meaning.
func ComparableText(value string) string {
	return polishLower.String(CollapseSpaces(value))
}
