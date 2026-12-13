package parse

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestParseYyyymmdd(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"20250210": "2025-02-10T00:00:00.000Z", " 20250210\r": "2025-02-10T00:00:00.000Z",
		"": "<nil>", "   ": "<nil>", "2025021": "<nil>", "2025-02-10": "<nil>", "ABCDEFGH": "<nil>",
		"20250230": "<nil>", "20251301": "<nil>", "00500101": "<nil>",
	}
	for in, want := range cases {
		got := iso(Yyyymmdd(in))
		assert.Equal(t, want, got, "%q: %s", in, got)
	}
}

func TestParseWmbDate(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"20240315": "2024-03-15T00:00:00.000Z", "2024031": "<nil>", "ABCDEFGH": "<nil>", "": "<nil>",
		"  20250101  ": "2025-01-01T00:00:00.000Z", "20241399": "<nil>",
	}
	for in, want := range cases {
		got := iso(WmbDate([]byte(in)))
		assert.Equal(t, want, got, "%q: %s", in, got)
	}
}

func TestDecodeISO88592(t *testing.T) {
	t.Parallel()
	got := []rune(Decode([]byte{0x41, 0x85, 0xa1, 0xb1, 0xef, 0xbb, 0xbf}))
	want := []rune{'A', 0xFFFD, 'Ą', 'ą', 'ď', 'ť', 'ż'}
	assert.Equal(t, want, got, "decode: %U", got)
}

func TestSplitLines(t *testing.T) {
	t.Parallel()
	got := SplitLines("a\r\nb\rc\nd\n\re")
	assert.Equal(t, []string{"a", "b", "c", "d", "", "e"}, got, "lines: %q", got)
}

func TestParseDate(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"01/01/2025": "2025-01-01", "1/1/2025": "2025-01-01", "29/02/2024": "2024-02-29",
		"31/02/2025": "invalid", "29/02/2023": "invalid", "01/13/2025": "invalid", "00/01/2025": "invalid",
		"1/1/25": "invalid", "x": "invalid", "": "invalid", "01/01": "invalid",
	}
	for in, want := range cases {
		d := Date(in)
		got := "invalid"
		if d != nil {
			got = time.Time(*d).Format("2006-01-02")
		}
		assert.Equal(t, want, got, "%q: %s", in, got)
	}
}

func TestDecodePolishLettersAndWarsaw(t *testing.T) {
	t.Parallel()
	// 0xB3 is ł and 0xBF is ż in ISO-8859-2.
	got := Decode([]byte{0xB3, 0x61, 0xBF})
	assert.Equal(t, "łaż", got, "decoded = %q", got)
	got = Decode([]byte("plain ascii"))
	assert.Equal(t, "plain ascii", got, "ascii = %q", got)
	got2 := loadWarsaw()
	assert.NotNil(t, got2, "warsaw = %v", got2)
	assert.Equal(t, "Europe/Warsaw", got2.String(), "warsaw = %v", got2)
}
