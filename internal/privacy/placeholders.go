// Package privacy holds the placeholder rules of the privacy policy text
// an operator fills in; rendering the policy is the SPA's job.
package privacy

import "regexp"

// PlaceholderPattern matches the fields the operator must fill in or remove, written [[what to enter]].
var PlaceholderPattern = regexp.MustCompile(`\[\[[^\]]*\]\]`)

// Placeholder wraps a label in double square brackets.
func Placeholder(label string) string { return "[[" + label + "]]" }

// HasPlaceholder reports whether the text holds an unresolved placeholder.
func HasPlaceholder(text string) bool { return PlaceholderPattern.MatchString(text) }

// CountPlaceholders counts every placeholder of the text.
func CountPlaceholders(text string) int { return len(PlaceholderPattern.FindAllStringIndex(text, -1)) }
