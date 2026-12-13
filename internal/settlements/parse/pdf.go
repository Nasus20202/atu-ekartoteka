// Package parse reads settlement printouts. The text of a PDF comes from a
// PageReader; ToRows turns its positioned items into the printed rows that the
// settlement parsers consume.
package parse

// Item is a run of text with the position of its baseline, measured from the
// top left of the page at scale 1.
type Item struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Text   string  `json:"text"`
}

// Page holds the non-blank items of one page in content order.
type Page struct {
	Number int    `json:"number"`
	Items  []Item `json:"items"`
}

// Row is one printed row.
type Row struct {
	Page int `json:"page"`
	// X is the left edge of the first item, which tells columns apart.
	X    float64 `json:"x"`
	Text string  `json:"text"`
}

// PageReader reads the text of every page with its position. It returns an
// error for a file it cannot read (not a PDF, truncated, empty).
type PageReader interface {
	ReadPages(data []byte) ([]Page, error)
}
