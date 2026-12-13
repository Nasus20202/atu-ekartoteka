package pdfreader

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// BenchmarkReadPrintout measures the pure-Go reader on a one-page
// settlement printout (the pdf_oxide reader it replaced needed about
// 1.1ms; giraffesyo/pdf needs about 0.5ms).
func BenchmarkReadPrintout(b *testing.B) {
	data, err := os.ReadFile("../testdata/printouts/utility-annotated-letter.pdf")
	require.NoError(b, err)
	r := New()
	_, err = r.ReadPages(data)
	require.NoError(b, err)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_, err := r.ReadPages(data)
		require.NoError(b, err)
	}
}
