package parse

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func item(text string, x, y float64) Item {
	return Item{Text: text, X: x, Y: y, Width: 10, Height: 10}
}

func texts(items []Item) []string {
	out := []string{}
	for _, row := range ToRows([]Page{{Number: 1, Items: items}}, nil) {
		out = append(out, row.Text)
	}
	return out
}

func TestToRows(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		items []Item
		want  []string
	}{
		{
			name:  "orders rows from the top and items from the left, whatever the file order",
			items: []Item{item("d", 20, 30), item("b", 20, 10), item("a", 0, 10)},
			want:  []string{"a b", "d"},
		},
		{
			name:  "joins baselines that differ slightly into one row",
			items: []Item{item("b", 20, 102.8), item("a", 0, 100), item("c", 0, 108.4)},
			want:  []string{"a b", "c"},
		},
		{
			name:  "joins touching items into one word",
			items: []Item{item("Na", 0, 10), item("zwa", 10.5, 10)},
			want:  []string{"Nazwa"},
		},
		{
			name:  "collapses unicode white space",
			items: []Item{item(" a\u00a0\u2003b\ufeff", 0, 10), item("c\u0085", 100, 10)},
			want:  []string{"a b\ufeff c"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := texts(tt.items)
			assert.Equal(t, tt.want, got, "got %q, want %q", got, tt.want)
		})
	}
}

func TestToRowsKeepsTheLeftEdgeAndThePage(t *testing.T) {
	t.Parallel()
	rows := ToRows([]Page{{Number: 3, Items: []Item{item("a", 148, 10)}}}, nil)

	want := []Row{{Page: 3, X: 148, Text: "a"}}
	assert.Equal(t, want, rows, "got %+v, want %+v", rows, want)
}

func TestToRowsFiltersItems(t *testing.T) {
	t.Parallel()
	small := Item{Text: "legend", X: 0, Y: 10, Width: 10, Height: 7}
	rows := ToRows([]Page{{Number: 1, Items: []Item{small, item("a", 20, 10)}}}, func(i Item) bool { return i.Height > 7.5 })

	assert.Len(t, rows, 1, "got %+v", rows)
	assert.Equal(t, "a", rows[0].Text, "got %+v", rows)
	assert.InDelta(t, float64(20), rows[0].X, 1e-9, "got %+v", rows)
}
