package parse

import (
	"reflect"
	"testing"
	"time"
)

func TestParseYyyymmdd(t *testing.T) {
	cases := map[string]string{
		"20250210": "2025-02-10T00:00:00.000Z", " 20250210\r": "2025-02-10T00:00:00.000Z",
		"": "<nil>", "   ": "<nil>", "2025021": "<nil>", "2025-02-10": "<nil>", "ABCDEFGH": "<nil>",
		"20250230": "<nil>", "20251301": "<nil>", "00500101": "<nil>",
	}
	for in, want := range cases {
		if got := iso(Yyyymmdd(in)); got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
}

func TestParseWmbDate(t *testing.T) {
	cases := map[string]string{
		"20240315": "2024-03-15T00:00:00.000Z", "2024031": "<nil>", "ABCDEFGH": "<nil>", "": "<nil>",
		"  20250101  ": "2025-01-01T00:00:00.000Z", "20241399": "<nil>",
	}
	for in, want := range cases {
		if got := iso(WmbDate([]byte(in))); got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
}

func TestDecodeISO88592(t *testing.T) {
	got := []rune(Decode([]byte{0x41, 0x85, 0xa1, 0xb1, 0xef, 0xbb, 0xbf}))
	want := []rune{'A', 0xFFFD, 'Ą', 'ą', 'ď', 'ť', 'ż'}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decode: %U", got)
	}
}

func TestSplitLines(t *testing.T) {
	got := SplitLines("a\r\nb\rc\nd\n\re")
	if !reflect.DeepEqual(got, []string{"a", "b", "c", "d", "", "e"}) {
		t.Errorf("lines: %q", got)
	}
}

func TestParseDate(t *testing.T) {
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
		if got != want {
			t.Errorf("%q: %s", in, got)
		}
	}
}

func TestDecodePolishLettersAndWarsaw(t *testing.T) {
	// 0xB3 is ł and 0xBF is ż in ISO-8859-2.
	if got := Decode([]byte{0xB3, 0x61, 0xBF}); got != "łaż" {
		t.Errorf("decoded = %q", got)
	}
	if got := Decode([]byte("plain ascii")); got != "plain ascii" {
		t.Errorf("ascii = %q", got)
	}
	if got := loadWarsaw(); got == nil || got.String() != "Europe/Warsaw" {
		t.Errorf("warsaw = %v", got)
	}
}
