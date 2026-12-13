package admin

import (
	"net/url"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/sorting"
)

func TestToPagination(t *testing.T) {
	cases := []struct{ page, limit, total, pages int64 }{{1, 20, 0, 0}, {1, 20, 1, 1}, {1, 20, 20, 1}, {2, 20, 21, 2}, {1, 7, 50, 8}}
	for _, c := range cases {
		if got := ToPagination(c.page, c.limit, c.total); got.TotalPages != c.pages {
			t.Errorf("%+v: %+v", c, got)
		}
	}
	if Skip(3, 20) != 40 {
		t.Error("Skip")
	}
}

func TestParseApartmentsQuery(t *testing.T) {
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
		if got := parse(c.raw); got.Page != c.page || got.Limit != c.limit {
			t.Errorf("%q: %+v", c.raw, got)
		}
	}
	got := parse("search=%20Lipowa%20&activeOnly=true&hoaId=h&assignableTo=u&sort=owner&order=desc")
	if got.Search != "Lipowa" || !got.ActiveOnly || got.HoaID != "h" || got.AssignableTo != "u" || got.Sort != ApartmentSortOwner || got.Order != sorting.Desc {
		t.Errorf("filters: %+v", got)
	}
	if got := parse("page=0x10"); got.Page != 1 {
		t.Errorf("a hexadecimal page is not a strict decimal and falls back: %+v", got)
	}
	if got := parse("sort=bogus&order=up&activeOnly=1"); got.Sort != "" || got.Order != sorting.Asc || got.ActiveOnly {
		t.Errorf("unknown values: %+v", got)
	}
}
