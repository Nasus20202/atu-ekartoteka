package auth

import (
	"strings"
	"unicode"
)

const (
	maxEmailBytes  = 254
	maxLocalBytes  = 64
	maxLabelLength = 63
	minTLDLength   = 2
)

// IsValidEmail is a structural check of a normalised address: it rejects only
// what can never receive mail. International local parts and IDN domains pass;
// quoted local parts, IP literals and single-label domains do not. There is no
// DNS lookup.
func IsValidEmail(email string) bool {
	if len(email) > maxEmailBytes || strings.ContainsFunc(email, isBlankOrControl) {
		return false
	}
	local, domain, ok := strings.Cut(email, "@")
	if !ok || strings.Contains(domain, "@") {
		return false
	}
	return isValidLocalPart(local) && isValidDomain(domain)
}

func isBlankOrControl(r rune) bool {
	return unicode.IsSpace(r) || unicode.In(r, unicode.Cc, unicode.Cf)
}

func isValidLocalPart(local string) bool {
	if local == "" || len(local) > maxLocalBytes {
		return false
	}
	for atom := range strings.SplitSeq(local, ".") {
		if atom == "" || strings.ContainsFunc(atom, func(r rune) bool { return !isLocalChar(r) }) {
			return false
		}
	}
	return true
}

func isLocalChar(r rune) bool {
	if r < unicode.MaxASCII {
		return isASCIIAlnum(r) || strings.ContainsRune("!#$%&'*+/=?^_`{|}~-", r)
	}
	return isWordRune(r)
}

func isASCIIAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// isWordRune is a letter, a combining mark or a digit of any script.
func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r)
}

func isValidDomain(domain string) bool {
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if !isValidLabel(label) {
			return false
		}
	}
	tld := []rune(labels[len(labels)-1])
	return len(tld) >= minTLDLength && strings.ContainsFunc(string(tld), func(r rune) bool { return !unicode.IsDigit(r) })
}

func isValidLabel(label string) bool {
	runes := []rune(label)
	if len(runes) == 0 || len(runes) > maxLabelLength || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	return !strings.ContainsFunc(label, func(r rune) bool { return r != '-' && !isWordRune(r) })
}
