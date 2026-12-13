// Package pdfreader reads settlement printouts with giraffesyo/pdf, a
// pure-Go (stdlib-only) positioned-text extractor. The reader is
// stateless and safe for concurrent use; the behaviour behind this seam
// is pinned by the fixture printouts in parse/testdata/printouts.
package pdfreader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	giraffe "github.com/giraffesyo/pdf"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
)

// errTruncated marks a file without the %%EOF trailer every complete PDF
// ends with. The extractor tolerates truncated files, so the trailer is
// checked here and a truncated file is refused.
var errTruncated = errors.New("pdfreader: truncated PDF")

var eofMarker = []byte("%%EOF")

const (
	eofTailBytes = 2048

	// Resource limits sized for settlement printouts (a few pages of
	// text with embedded fonts), far below generic PDF abuse levels.
	maxStreamBytes      = 32 << 20
	maxOperatorsPerPage = 200_000
	maxGlyphsPerPage    = 100_000
	maxFormDepth        = 8
	maxPages            = 200
)

// Reader reads PDF pages with giraffesyo/pdf.
type Reader struct{}

var _ parse.PageReader = (*Reader)(nil)

// New returns a Reader.
func New() *Reader { return &Reader{} }

// ReadPages implements parse.PageReader (background context).
func (r *Reader) ReadPages(data []byte) ([]parse.Page, error) {
	return r.ReadPagesContext(context.Background(), data)
}

// ReadPagesContext converts every glyph of every page to an Item in the
// shape the parsers expect: x from the left, y from the top at scale 1
// (page height minus the glyph's bottom-origin baseline y), width the
// glyph advance, height the font size. Whitespace-only glyphs are
// skipped. Glyphs come in unrotated page space, so page rotation is
// applied here to land in display space; a non-zero MediaBox origin is
// accounted for. The context is checked between pages (the extractor
// also honours it during extraction).
func (r *Reader) ReadPagesContext(ctx context.Context, data []byte) ([]parse.Page, error) {
	if tail := data[max(0, len(data)-eofTailBytes):]; !bytes.Contains(tail, eofMarker) {
		return nil, errTruncated
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	doc, err := giraffe.ExtractWithOptions(ctx, bytes.NewReader(data), int64(len(data)), giraffe.Options{
		Concurrency: 1,
		Limits: giraffe.Limits{
			MaxStreamBytes:      maxStreamBytes,
			MaxOperatorsPerPage: maxOperatorsPerPage,
			MaxGlyphsPerPage:    maxGlyphsPerPage,
			MaxFormDepth:        maxFormDepth,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("pdfreader: %w", err)
	}
	if len(doc.Pages) > maxPages {
		return nil, fmt.Errorf("pdfreader: %d pages exceeds the %d page limit", len(doc.Pages), maxPages)
	}
	pages := make([]parse.Page, 0, len(doc.Pages))
	for _, page := range doc.Pages {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		items := make([]parse.Item, 0, len(page.Glyphs))
		for _, glyph := range page.Glyphs {
			if strings.TrimSpace(glyph.Text) == "" {
				continue
			}
			x, y, width := displayGlyph(page, glyph)
			items = append(items, parse.Item{
				X:      x,
				Y:      y,
				Width:  width,
				Height: glyph.Size,
				Text:   glyph.Text,
			})
		}
		pages = append(pages, parse.Page{Number: page.Number, Items: items})
	}
	return pages, nil
}

// displayGlyph maps a glyph's unrotated baseline origin into display
// space (origin at the top left of the rotated MediaBox). The fixtures
// are unrotated A4 (MinX=MinY=0), where this reduces to
// x = glyph.X, y = MediaBox.MaxY - glyph.Y.
func displayGlyph(page giraffe.Page, glyph giraffe.Glyph) (x, y, width float64) {
	box := page.MediaBox
	switch ((page.Rotation % 360) + 360) % 360 {
	case 90: // rotated clockwise: original top edge becomes the right edge
		return glyph.Y - box.MinY, glyph.X - box.MinX, glyph.Size
	case 180:
		return box.MaxX - glyph.X, glyph.Y - box.MinY, glyph.Advance
	case 270:
		return box.MaxY - glyph.Y, box.MaxX - glyph.X, glyph.Size
	default:
		return glyph.X - box.MinX, box.MaxY - glyph.Y, glyph.Advance
	}
}
