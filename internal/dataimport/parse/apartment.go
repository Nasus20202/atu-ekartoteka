package parse

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/shared/isotime"
)

// sharePattern is the plain decimal shape a share field may carry.
var sharePattern = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

// ownerIDPrefix starts owner rows; others (e.g. N for leases) are not apartments.
const ownerIDPrefix = "W"

// IsOwnerID reports an owner row id.
func IsOwnerID(id string) bool {
	return strings.HasPrefix(strings.TrimSpace(id), ownerIDPrefix)
}

// ApartmentEntry is one row of lok.txt.
type ApartmentEntry struct {
	ExternalOwnerID     string  `json:"externalOwnerId"`
	ExternalApartmentID string  `json:"externalApartmentId"`
	Owner               string  `json:"owner"`
	Email               string  `json:"email"`
	Address             string  `json:"address"`
	Building            string  `json:"building"`
	Number              string  `json:"number"`
	PostalCode          string  `json:"postalCode"`
	City                string  `json:"city"`
	ShareNumerator      float64 `json:"shareNumerator"`
	ShareDenominator    float64 `json:"shareDenominator"`
	IsOwner             bool    `json:"isOwner"`
	// Owner period; ValidFrom is nil when blank or invalid, ValidTo for the current owner
	ValidFrom *time.Time `json:"validFrom"`
	ValidTo   *time.Time `json:"validTo"`
}

const (
	apartmentMinFields      = 13
	apartmentStandardFields = 14
	defaultExternalIDIndex  = 3
)

// Standard row: id(0)#owner(1)#?(2)#externalId(3)#address#building#number#
// postalCode#city#email#validFrom#validTo#area#height. Rows with more than 14
// fields have "#" inside the owner name.
func parseApartmentLine(line string) (ApartmentEntry, bool, error) {
	fields := strings.Split(line, fieldSeparator)
	if len(fields) < apartmentMinFields {
		return ApartmentEntry{}, false, nil
	}
	field := func(index int) string {
		if index < len(fields) {
			return fields[index]
		}
		return ""
	}
	extra := max(len(fields)-apartmentStandardFields, 0)
	at := defaultExternalIDIndex + extra
	id := fields[0]

	// A missing share counts as zero; a present one must be a plain decimal.
	share := func(value string) (float64, error) {
		value = strings.TrimSpace(value)
		if value == "" {
			return 0, nil
		}
		if !sharePattern.MatchString(value) {
			return 0, fmt.Errorf("invalid share %q in lok.txt", value)
		}
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil || math.IsInf(parsed, 0) {
			return 0, fmt.Errorf("invalid share %q in lok.txt", value)
		}
		if parsed == 0 {
			return 0, nil
		}
		return parsed, nil
	}
	numerator, err := share(field(at + 9))
	if err != nil {
		return ApartmentEntry{}, false, err
	}
	denominator, err := share(field(at + 10))
	if err != nil {
		return ApartmentEntry{}, false, err
	}

	return ApartmentEntry{
		ExternalOwnerID:     strings.TrimSpace(id),
		ExternalApartmentID: strings.TrimSpace(field(at)),
		Owner:               strings.TrimSpace(strings.Join(fields[1:2+extra], fieldSeparator)),
		Address:             strings.TrimSpace(field(at + 1)),
		Building:            strings.TrimSpace(field(at + 2)),
		Number:              strings.TrimSpace(field(at + 3)),
		PostalCode:          strings.TrimSpace(field(at + 4)),
		City:                strings.TrimSpace(field(at + 5)),
		Email:               strings.TrimSpace(field(at + 6)),
		ValidFrom:           Yyyymmdd(field(at + 7)),
		ValidTo:             Yyyymmdd(field(at + 8)),
		ShareNumerator:      numerator,
		ShareDenominator:    denominator,
		IsOwner:             IsOwnerID(id),
	}, true, nil
}

// Apartments reads lok.txt; rows with fewer than 13 fields are skipped, and
// an unreadable share fails the whole file.
func Apartments(content []byte) ([]ApartmentEntry, error) {
	entries := []ApartmentEntry{}
	for _, line := range nonBlankLines(Decode(content)) {
		entry, ok, err := parseApartmentLine(line)
		if err != nil {
			return nil, err
		}
		if ok {
			entries = append(entries, entry)
		}
	}
	return entries, nil
}

// UniqueApartments keeps the first owner row of each owner#apartment pair.
func UniqueApartments(entries []ApartmentEntry) []ApartmentEntry {
	seen := map[string]bool{}
	unique := []ApartmentEntry{}
	for _, entry := range entries {
		key := dataimport.ApartmentKey(entry.ExternalOwnerID, entry.ExternalApartmentID)
		if entry.IsOwner && !seen[key] {
			seen[key] = true
			unique = append(unique, entry)
		}
	}
	return unique
}

// MarshalJSON writes the owner period as Date.toJSON did.
func (e ApartmentEntry) MarshalJSON() ([]byte, error) {
	type plain ApartmentEntry
	return json.Marshal(struct {
		plain
		ValidFrom *isotime.Time `json:"validFrom"`
		ValidTo   *isotime.Time `json:"validTo"`
	}{plain(e), isotime.Ptr(e.ValidFrom), isotime.Ptr(e.ValidTo)})
}
