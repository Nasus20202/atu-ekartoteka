package voting

import (
	"net/url"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
)

// SortKey is a column of the admin's list of votings.
type SortKey string

// Columns the list can be sorted by.
const (
	SortTitle     SortKey = "title"
	SortHOA       SortKey = "hoa"
	SortStatus    SortKey = "status"
	SortQuestions SortKey = "questions"
	SortBallots   SortKey = "ballots"
	SortEndsAt    SortKey = "endsAt"
	SortCreatedAt SortKey = "createdAt"
)

// SortLabels are the Polish column names.
var SortLabels = map[SortKey]string{
	SortTitle:     "Tytuł",
	SortHOA:       "Wspólnota",
	SortStatus:    "Stan",
	SortQuestions: "Pytania",
	SortBallots:   "Oddane głosy",
	SortEndsAt:    "Termin",
	SortCreatedAt: "Utworzono",
}

// Query parameters of the list.
const (
	ParamHOA    = "hoa"
	ParamStatus = "status"
	ParamSort   = "sort"
	ParamOrder  = "order"
)

// ListQuery is how the admin's list of votings is narrowed and ordered.
type ListQuery struct {
	HoaID     *string
	Status    *Status
	SortKey   SortKey
	Direction sorting.Direction
}

// AllVotings is the list without parameters: everything, newest first.
var AllVotings = ListQuery{SortKey: SortCreatedAt, Direction: sorting.Desc}

// ParseListQuery reads the address; anything unknown or repeated is ignored.
func ParseListQuery(params url.Values) ListQuery {
	read := func(name string) string {
		if values := params[name]; len(values) == 1 {
			return values[0]
		}
		return ""
	}
	query := AllVotings
	if hoaID := read(ParamHOA); hoaID != "" {
		query.HoaID = &hoaID
	}
	if status := read(ParamStatus); IsStatus(status) {
		value := Status(status)
		query.Status = &value
	}
	key, direction := read(ParamSort), read(ParamOrder)
	if _, known := SortLabels[SortKey(key)]; known && sorting.IsDirection(direction) {
		query.SortKey, query.Direction = SortKey(key), sorting.Direction(direction)
	}
	return query
}
