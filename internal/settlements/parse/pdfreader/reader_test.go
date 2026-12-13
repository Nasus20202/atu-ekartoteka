package pdfreader

import (
	"fmt"
	"strings"

	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	giraffe "github.com/giraffesyo/pdf"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
)

const testdata = "../testdata"

func corpusPDF(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(testdata, "printouts", name))
	require.NoError(t, err)
	return data
}

func newTestReader(t *testing.T) *Reader {
	t.Helper()
	return New()
}

func TestRejectsWhatIsNotAPDF(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	for name, data := range map[string][]byte{"text": []byte("not a pdf"), "empty": {}, "nil": nil} {
		_, err := r.ReadPages(data)
		assert.NotNil(t, err, "%s: no error", name)
	}
}

func TestReaderStaysUsableAfterAnError(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	_, err := r.ReadPages([]byte("not a pdf"))
	require.NotNil(t, err, "no error")
	pages, err := r.ReadPages(corpusPDF(t, "invoice.pdf"))
	require.NoError(t, err)
	// Glyphs are per-character items; the row assembly joins them back
	// into the printed line.
	rows := parse.ToRows(pages, nil)
	found := false
	for _, row := range rows {
		if row.Text == "Faktura VAT 1/2026" {
			found = true
		}
	}
	require.True(t, found, "rows: %+v", rows)
}

func TestPrintoutReadsEveryPage(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	data := corpusPDF(t, "utility-negative-total.pdf")
	pages, err := r.ReadPages(data)
	require.NoError(t, err)
	require.Equal(t, 1, len(pages), "got %d pages", len(pages))
	for i, p := range pages {
		require.Equal(t, i+1, p.Number, "page %d has number %d", i, p.Number)
	}
}

func TestConcurrentReads(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	data := corpusPDF(t, "invoice.pdf")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 5 {
				_, err := r.ReadPages(data)
				assert.NoError(t, err)
			}
		})
	}
	wg.Wait()
}

func TestCancelledContextStopsReading(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := r.ReadPagesContext(ctx, corpusPDF(t, "utility-negative-total.pdf"))
	require.NotNil(t, err, "cancelled context: no error")
}

func TestRejectsTruncatedPDF(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	data := corpusPDF(t, "invoice.pdf")
	_, err := r.ReadPages(data[:len(data)/2])
	require.NotNil(t, err, "truncated PDF: no error")
}

func TestRejectsEncryptedPDF(t *testing.T) {
	t.Parallel()
	r := newTestReader(t)
	_, err := r.ReadPages(encryptedFixture())
	require.NotNil(t, err, "encrypted PDF: no error")
}

// encryptedFixture builds a minimal one-page PDF whose trailer carries
// an Encrypt dictionary, with correct xref offsets.
func encryptedFixture() []byte {
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"<< /Length 44 >>\nstream\nBT /F1 12 Tf 72 720 Td (Hello) Tj ET\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Filter /Standard /V 1 /R 2 /Length 40 /O (xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx) /U (yyyyyyyyyyyyyyyyyyyyyyyyyyyyyyyy) /P -44 >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := []int{}
	for i, body := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := b.Len()
	b.WriteString("xref\n0 7\n")
	b.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 7 /Root 1 0 R /Encrypt 6 0 R >>\nstartxref\n%d\n%%%%EOF", xref)
	return []byte(b.String())
}

func TestDisplayGlyphRotations(t *testing.T) {
	t.Parallel()
	box := giraffe.Rect{MinX: 10, MinY: 20, MaxX: 210, MaxY: 320}
	glyph := giraffe.Glyph{X: 60, Y: 120, Size: 12, Advance: 7}
	cases := map[int][3]float64{
		0:   {50, 200, 7},
		90:  {100, 50, 12},
		180: {150, 100, 7},
		270: {200, 150, 12},
		360: {50, 200, 7},
		450: {100, 50, 12},
		-90: {200, 150, 12},
	}
	for rotation, want := range cases {
		page := giraffe.Page{MediaBox: box, Rotation: rotation}
		x, y, width := displayGlyph(page, glyph)
		assert.Equal(t, want, [3]float64{x, y, width}, "rotation %d = (%v,%v,%v), want %v", rotation, x, y, width, want)
	}
}

func TestReadPagesContextCancelled(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	data, err := os.ReadFile("../testdata/printouts/utility-negative-total.pdf")
	require.NoError(t, err)
	_, err = New().ReadPagesContext(ctx, data)
	assert.NotNil(t, err, "cancelled read must fail")
}

func TestReadPagesSkipsWhitespaceGlyphs(t *testing.T) {
	t.Parallel()
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		"<< /Length 58 >>\nstream\nBT /F1 12 Tf 72 720 Td (Hello) Tj ( ) Tj (World) Tj ET\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var b strings.Builder
	b.WriteString("%PDF-1.4\n")
	offsets := []int{}
	for i, body := range objects {
		offsets = append(offsets, b.Len())
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := b.Len()
	b.WriteString("xref\n0 6\n")
	b.WriteString("0000000000 65535 f \n")
	for _, off := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF", xref)

	pages, err := New().ReadPages([]byte(b.String()))
	require.NoError(t, err)
	for _, page := range pages {
		for _, item := range page.Items {
			assert.NotEqual(t, "", strings.TrimSpace(item.Text), "whitespace-only item leaked: %q", item.Text)
		}
	}
}
