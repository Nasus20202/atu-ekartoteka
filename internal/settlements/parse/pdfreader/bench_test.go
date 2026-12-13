package pdfreader

import (
	"os"
	"testing"
)

// BenchmarkReadPrintout measures the pure-Go reader on a one-page
// settlement printout (the pdf_oxide reader it replaced needed about
// 1.1ms; giraffesyo/pdf needs about 0.5ms).
func BenchmarkReadPrintout(b *testing.B) {
	data, err := os.ReadFile("../testdata/printouts/utility-annotated-letter.pdf")
	if err != nil {
		b.Fatal(err)
	}
	r := New()
	if _, err := r.ReadPages(data); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, err := r.ReadPages(data); err != nil {
			b.Fatal(err)
		}
	}
}
