// Package settlementtest builds the sample printouts, parsed records and
// stored rows that the settlement tests, the store tests and the E2E tool
// share; a port of src/__tests__/helpers/settlement-pdf.
package settlementtest

import (
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
)

// FixtureRow is one printed row of a generated sample printout. Zero X and
// Size mean the defaults of the renderer (FixtureLeft and 9).
type FixtureRow struct {
	Text string
	X    float64
	Size float64
}

// FixturePage is the rows of one page, top to bottom.
type FixturePage []FixtureRow

// Positions of the generated printouts.
const (
	FixtureLeft       = 24
	FixtureRecipientX = 148
	LegendSize        = 7
)

// R is a row at the default position and size.
func R(text string) FixtureRow { return FixtureRow{Text: text} }

// RX is a row at a position.
func RX(text string, x float64) FixtureRow { return FixtureRow{Text: text, X: x} }

// FixtureRows are the rows as the reader would return them, for parser tests
// without a PDF.
func FixtureRows(pages ...FixturePage) []parse.Row {
	rows := []parse.Row{}
	for i, page := range pages {
		for _, r := range page {
			x := r.X
			if x == 0 {
				x = FixtureLeft
			}
			rows = append(rows, parse.Row{Page: i + 1, X: x, Text: r.Text})
		}
	}
	return rows
}

// WithoutLegend drops the small legend, as the reader does before the rows
// reach the annual parser.
func WithoutLegend(page FixturePage) FixturePage {
	out := FixturePage{}
	for _, r := range page {
		if r.Size != LegendSize {
			out = append(out, r)
		}
	}
	return out
}

// Spliced is Array.prototype.toSpliced(at, 0, rows...); a negative index
// counts from the end.
func Spliced(page FixturePage, at int, rows ...FixtureRow) FixturePage {
	if at < 0 {
		at += len(page)
	}
	out := append(FixturePage{}, page[:at]...)
	out = append(out, rows...)
	return append(out, page[at:]...)
}

// Filtered keeps the rows the predicate accepts.
func Filtered(page FixturePage, keep func(FixtureRow) bool) FixturePage {
	out := FixturePage{}
	for _, r := range page {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}
