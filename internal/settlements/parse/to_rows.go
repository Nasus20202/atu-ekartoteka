package parse

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

// The report templates shift the baselines of one printed row by up to 2.8
// units, while separate rows are at least 5.6 units apart
const rowTolerance = 4

// Items closer than this share of the text height are one word
const wordGapRatio = 0.15

func rowText(items []Item) string {
	var text strings.Builder
	var end float64
	started := false

	for _, item := range items {
		touching := started && item.X-end < item.Height*wordGapRatio
		if started && !touching {
			text.WriteByte(' ')
		}
		text.WriteString(item.Text)
		end = item.X + item.Width
		started = true
	}

	return strings.Join(strings.FieldsFunc(text.String(), unicode.IsSpace), " ")
}

// ToRows joins the items of the pages into printed rows, top to bottom. The
// order of the text inside the file differs between templates, so only
// positions count. A nil include keeps every item.
func ToRows(pages []Page, include func(Item) bool) []Row {
	rows := []Row{}
	for _, page := range pages {
		sorted := make([]Item, 0, len(page.Items))
		for _, item := range page.Items {
			if include == nil || include(item) {
				sorted = append(sorted, item)
			}
		}
		slices.SortStableFunc(sorted, func(a, b Item) int { return cmp.Compare(a.Y, b.Y) })

		var groups [][]Item
		for _, item := range sorted {
			last := len(groups) - 1
			if last >= 0 && item.Y-groups[last][len(groups[last])-1].Y <= rowTolerance {
				groups[last] = append(groups[last], item)
			} else {
				groups = append(groups, []Item{item})
			}
		}

		for _, group := range groups {
			ordered := slices.Clone(group)
			slices.SortStableFunc(ordered, func(a, b Item) int { return cmp.Compare(a.X, b.X) })
			rows = append(rows, Row{Page: page.Number, X: ordered[0].X, Text: rowText(ordered)})
		}
	}
	return rows
}
