package hoa

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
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
	t.Parallel()
	cases := map[string][]string{
		`["b","a"]`: {"b", "a"}, "": {}, "{oops": {}, `{"a":1}`: {}, `"a"`: {}, `["a",1,null,"b"]`: {"a", "b"},
	}
	for raw, want := range cases {
		got := ParseOrder(raw)
		assert.Equal(t, want, got, "ParseOrder(%q) = %v, want %v", raw, got, want)
		assert.NotNil(t, got, "ParseOrder(%q) = %v, want %v", raw, got, want)
	}
}

func TestSortByOrder(t *testing.T) {
	t.Parallel()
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
		got := idsOf(SortByOrder(list, c.order, idOf))
		assert.Equal(t, c.want, got, "%s: %v, want %v", c.name, got, c.want)
	}
	input := items("a", "b", "c", "d")
	SortByOrder(input, []string{"d"}, idOf)
	assert.Equal(t, []string{"a", "b", "c", "d"}, idsOf(input), "the input is not changed")
}

func TestMoveID(t *testing.T) {
	t.Parallel()
	ids := []string{"a", "b", "c", "d"}
	cases := []struct {
		from, to int
		want     []string
	}{
		{0, 2, []string{"b", "c", "a", "d"}}, {3, 1, []string{"a", "d", "b", "c"}}, {1, 1, ids},
		{-1, 2, ids}, {1, 4, ids}, {4, 1, ids},
	}
	for _, c := range cases {
		got := MoveID(ids, c.from, c.to)
		assert.Equal(t, c.want, got, "MoveID(%d, %d) = %v", c.from, c.to, got)
	}
	got := MoveID(ids, 1, 1)
	got[0] = "z"
	assert.Equal(t, "a", ids[0], "MoveID returns a copy")
}

func TestToListItemDto(t *testing.T) {
	t.Parallel()
	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	dto := ToListItemDto(ListItemSource{ID: "hoa-1", ExternalID: "W1", Name: "Wspólnota", ApartmentCount: 3, CreatedAt: created, UpdatedAt: created})
	assert.Equal(t, 3, dto.ApartmentCount, "got %+v", dto)
	assert.Nil(t, dto.ApartmentsDataDate, "got %+v", dto)
	assert.Nil(t, dto.ChargesDataDate, "got %+v", dto)
}

func TestToNoticeDto(t *testing.T) {
	t.Parallel()
	header, footer := "Nagłówek", "Stopka"
	dto := ToNoticeDto(HomeownersAssociation{ID: "h1", ExternalID: "EXT", Name: "Wspólnota", Header: &header, Footer: &footer})
	assert.Equal(t, "h1", dto.ID, "dto = %+v", dto)
	assert.Equal(t, "EXT", dto.ExternalID, "dto = %+v", dto)
	assert.NotNil(t, dto.Header, "dto = %+v", dto)
	assert.Equal(t, "Nagłówek", *dto.Header, "dto = %+v", dto)
	assert.NotNil(t, dto.Footer, "dto = %+v", dto)
	assert.Equal(t, "Stopka", *dto.Footer, "dto = %+v", dto)
	empty := ToNoticeDto(HomeownersAssociation{})
	assert.Nil(t, empty.Header, "empty dto = %+v", empty)
	assert.Nil(t, empty.Footer, "empty dto = %+v", empty)
	assert.Equal(t, "", empty.Name, "empty dto = %+v", empty)
}
