// Package labels formats the names shown for apartments.
package labels

import (
	"regexp"
	"strings"
)

var spaceBeforeSlash = regexp.MustCompile(`\s+/`)

// Apartment carries the parts of an apartment label.
type Apartment struct {
	Address  *string
	Building *string
	Number   string
}

// FormatApartment renders "Street 12/3": address, building and number.
func FormatApartment(apartment Apartment) string {
	label := deref(apartment.Address) + " " + deref(apartment.Building) + "/" + apartment.Number
	return strings.TrimSpace(spaceBeforeSlash.ReplaceAllString(label, " /"))
}

// FormatOwnedApartment renders "Street 12/3 – Owner" when there is an owner.
func FormatOwnedApartment(apartment Apartment, owner *string) string {
	address := FormatApartment(apartment)
	if deref(owner) == "" {
		return address
	}
	return address + " – " + *owner
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
