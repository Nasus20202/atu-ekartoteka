package apartments

import (
	"strings"
)

// BuildingNumberSeparator splits "17/12" into the building and the number.
const BuildingNumberSeparator = "/"

// Field is a text column of an apartment that a search matches.
type Field string

// Searchable columns.
const (
	FieldNumber              Field = "number"
	FieldOwner               Field = "owner"
	FieldEmail               Field = "email"
	FieldAddress             Field = "address"
	FieldBuilding            Field = "building"
	FieldCity                Field = "city"
	FieldExternalOwnerID     Field = "externalOwnerId"
	FieldExternalApartmentID Field = "externalApartmentId"
)

// Contains matches a column that holds the text, ignoring case.
type Contains struct {
	Field Field
	Text  string
}

// Match is a set of conditions that must all hold (a conjunction of Contains).
type Match []Contains

// Search is what the admin's search text asks for. A plain text gives Any: at least one Match
// holds. The "building/number" form gives BuildingAnyOf (at least one Match holds) and
// NumberContains, which must both hold when set. An empty Search matches everything.
type Search struct {
	Any            []Match
	BuildingAnyOf  []Match
	NumberContains string
}

// IsEmpty reports whether the search restricts nothing.
func (s Search) IsEmpty() bool {
	return len(s.Any) == 0 && len(s.BuildingAnyOf) == 0 && s.NumberContains == ""
}

func single(field Field, text string) Match { return Match{{field, text}} }

// addressWithBuilding reads "ul. Lipowa 10" as the address followed by the building of a label.
func addressWithBuilding(text string) []Match {
	lastSpace := strings.LastIndex(text, " ")
	if lastSpace < 0 {
		return nil
	}
	return []Match{{
		{FieldAddress, strings.TrimSpace(text[:lastSpace])},
		{FieldBuilding, text[lastSpace+1:]},
	}}
}

// BuildSearch turns the admin's search text into conditions: "17/12" means building 17,
// number 12; "ul. Lipowa 17/12" adds the address. The text is expected trimmed.
func BuildSearch(search string) Search {
	if search == "" {
		return Search{}
	}
	if strings.Contains(search, BuildingNumberSeparator) {
		parts := strings.Split(search, BuildingNumberSeparator)
		buildingPart, numberPart := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
		result := Search{NumberContains: numberPart}
		if buildingPart != "" {
			result.BuildingAnyOf = append([]Match{single(FieldBuilding, buildingPart)}, addressWithBuilding(buildingPart)...)
		}
		return result
	}
	matches := []Match{
		single(FieldNumber, search), single(FieldOwner, search), single(FieldEmail, search),
		single(FieldAddress, search), single(FieldBuilding, search), single(FieldCity, search),
		single(FieldExternalOwnerID, search), single(FieldExternalApartmentID, search),
	}
	return Search{Any: append(matches, addressWithBuilding(search)...)}
}
