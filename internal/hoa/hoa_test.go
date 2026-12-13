package hoa

import (
	"slices"
	"testing"
	"time"
)

type idItem struct{ ID string }

func idOf(item idItem) string { return item.ID }

func items(ids ...string) []idItem {
	list := make([]idItem, len(ids))
	for index, id := range ids {
		list[index] = idItem{id}
	}
	return list
}

func idsOf(list []idItem) []string {
	ids := make([]string, len(list))
	for index, item := range list {
		ids[index] = item.ID
	}
	return ids
}

func TestParseOrder(t *testing.T) {
	cases := map[string][]string{
		`["b","a"]`: {"b", "a"}, "": {}, "{oops": {}, `{"a":1}`: {}, `"a"`: {}, `["a",1,null,"b"]`: {"a", "b"},
	}
	for raw, want := range cases {
		if got := ParseOrder(raw); !slices.Equal(got, want) || got == nil {
			t.Errorf("ParseOrder(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestSortByOrder(t *testing.T) {
	list := items("a", "b", "c", "d")
	cases := []struct {
		name  string
		order []string
		want  []string
	}{
		{"nothing stored keeps the order", nil, []string{"a", "b", "c", "d"}},
		{"stored order", []string{"c", "a", "d", "b"}, []string{"c", "a", "d", "b"}},
		{"missing items go last in their order", []string{"c", "a"}, []string{"c", "a", "b", "d"}},
		{"stored ids without an item are ignored", []string{"x", "b", "y", "a"}, []string{"b", "a", "c", "d"}},
	}
	for _, c := range cases {
		if got := idsOf(SortByOrder(list, c.order, idOf)); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	input := items("a", "b", "c", "d")
	SortByOrder(input, []string{"d"}, idOf)
	if !slices.Equal(idsOf(input), []string{"a", "b", "c", "d"}) {
		t.Error("the input is not changed")
	}
}

func TestMoveID(t *testing.T) {
	ids := []string{"a", "b", "c", "d"}
	cases := []struct {
		from, to int
		want     []string
	}{
		{0, 2, []string{"b", "c", "a", "d"}}, {3, 1, []string{"a", "d", "b", "c"}}, {1, 1, ids},
		{-1, 2, ids}, {1, 4, ids}, {4, 1, ids},
	}
	for _, c := range cases {
		if got := MoveID(ids, c.from, c.to); !slices.Equal(got, c.want) {
			t.Errorf("MoveID(%d, %d) = %v", c.from, c.to, got)
		}
	}
	got := MoveID(ids, 1, 1)
	got[0] = "z"
	if ids[0] != "a" {
		t.Error("MoveID returns a copy")
	}
}

func TestToListItemDto(t *testing.T) {
	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	dto := ToListItemDto(ListItemSource{ID: "hoa-1", ExternalID: "W1", Name: "Wspólnota", ApartmentCount: 3, CreatedAt: created, UpdatedAt: created})
	if dto.ApartmentCount != 3 || dto.ApartmentsDataDate != nil || dto.ChargesDataDate != nil {
		t.Errorf("got %+v", dto)
	}
}

func TestToNoticeDto(t *testing.T) {
	header, footer := "Nagłówek", "Stopka"
	dto := ToNoticeDto(HomeownersAssociation{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", Header: &header, Footer: &footer})
	if dto.ID != "h1" || dto.ExternalID != "EXT" || dto.Header == nil || *dto.Header != "Nagłówek" || dto.Footer == nil || *dto.Footer != "Stopka" {
		t.Errorf("dto = %+v", dto)
	}
	empty := ToNoticeDto(HomeownersAssociation{})
	if empty.Header != nil || empty.Footer != nil || empty.Name != "" {
		t.Errorf("empty dto = %+v", empty)
	}
}
