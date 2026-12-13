package admin

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
)

func TestToPagination(t *testing.T) {
	t.Parallel()
	cases := []struct{ page, limit, total, pages int64 }{{1, 20, 0, 0}, {1, 20, 1, 1}, {1, 20, 20, 1}, {2, 20, 21, 2}, {1, 7, 50, 8}}
	for _, c := range cases {
		got := ToPagination(c.page, c.limit, c.total)
		assert.Equal(t, c.pages, got.TotalPages, "%+v: %+v", c, got)
	}
	assert.Equal(t, int64(40), Skip(3, 20), "Skip")
}

func TestParseApartmentsQuery(t *testing.T) {
	t.Parallel()
	parse := func(raw string) ApartmentsQuery {
		params, _ := url.ParseQuery(raw)
		return ParseApartmentsQuery(params)
	}
	cases := []struct {
		raw         string
		page, limit int64
	}{
		{"", 1, 20}, {"page=3&limit=10", 3, 10}, {"page=0", 1, 20}, {"page=-4", 1, 20}, {"page=abc&limit=xyz", 1, 20},
		{"limit=0", 1, 20}, {"page=2abc", 1, 20}, {"limit=-5", 1, 1}, {"page=%202", 2, 20},
	}
	for _, c := range cases {
		got := parse(c.raw)
		assert.Equal(t, c.page, got.Page, "%q: %+v", c.raw, got)
		assert.Equal(t, c.limit, got.Limit, "%q: %+v", c.raw, got)
	}
	got := parse("search=%20Lipowa%20&activeOnly=true&hoaId=h&assignableTo=u&sort=owner&order=desc")
	assert.Equal(t, "Lipowa", got.Search, "filters: %+v", got)
	assert.True(t, got.ActiveOnly, "filters: %+v", got)
	assert.Equal(t, "h", got.HoaID, "filters: %+v", got)
	assert.Equal(t, "u", got.AssignableTo, "filters: %+v", got)
	assert.Equal(t, ApartmentSortOwner, got.Sort, "filters: %+v", got)
	assert.Equal(t, sorting.Desc, got.Order, "filters: %+v", got)
	got = parse("page=0x10")
	assert.Equal(t, int64(1), got.Page, "a hexadecimal page is not a strict decimal and falls back: %+v", got)
	got = parse("sort=bogus&order=up&activeOnly=1")
	assert.EqualValues(t, "", got.Sort, "unknown values: %+v", got)
	assert.Equal(t, sorting.Asc, got.Order, "unknown values: %+v", got)
	assert.False(t, got.ActiveOnly, "unknown values: %+v", got)
}
