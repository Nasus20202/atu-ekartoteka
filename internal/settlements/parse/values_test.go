package parse

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"testing"
)

func TestParsePrintedDate(t *testing.T) {
	for value, want := range map[string]string{"30/09/2022": "2022-09-30", "29/02/2024": "2024-02-29", "01/01/0100": "0100-01-01"} {
		if got, ok := parsePrintedDate(value); !ok || got != want {
			t.Errorf("%s: %q %v", value, got, ok)
		}
	}
	// time.Date maps the years 0 to 99 to 1900 to 1999; firstFullYear refuses them first
	for _, value := range []string{"31/02/2022", "29/02/2023", "00/01/2022", "01/13/2022", "01/01/0099"} {
		if got, ok := parsePrintedDate(value); ok {
			t.Errorf("%s: accepted as %q", value, got)
		}
	}
}

func TestPatternsMatchNormalisedRows(t *testing.T) {
	// rowText turns every Unicode space into a plain space, so the patterns
	// only need \s and \S.
	normalised := func(text string) string {
		return rowText([]Item{{Text: text}})
	}
	if m := utilityOwner.FindStringSubmatch(normalised("Klient:\u00a0Kowalska Anna")); m == nil || m[1] != "Kowalska Anna" {
		t.Errorf("NBSP after the label: %q", m)
	}
	if m := utilityApartment.FindStringSubmatch(normalised("Lokal: A\u2003Nazwa:x")); m == nil || m[1] != "A" {
		t.Errorf("em space between columns: %q", m)
	}
	if !utilityApartment.MatchString(normalised("Lokal: A\u0085Nazwa:x")) {
		t.Error("U+0085 separates the columns once normalised")
	}
	if m := utilityService.FindStringSubmatch(normalised("Usługa:a\u2028b")); m == nil || m[1] != "a b" {
		t.Errorf("line separator: %q", m)
	}
	if m := utilitySummary.FindStringSubmatch("CW : 1 - 1 = 0 0"); m == nil || m[1] != "CW " {
		t.Errorf("summary code: %q", m)
	}
}

func gz(data []byte) string {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write(data)
	_ = w.Close()
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestDecodeUpload(t *testing.T) {
	got, err := DecodeUpload("a.pdf", gz([]byte("%PDF")))
	if err != nil || got.FileName != "a.pdf" || string(got.Data) != "%PDF" {
		t.Errorf("%+v %v", got, err)
	}
	if got, err := DecodeUpload("a.pdf", gz(make([]byte, MaxFileBytes))); err != nil || len(got.Data) != MaxFileBytes {
		t.Error("a file of the limit")
	}
	for name, content := range map[string]string{
		"too large":    gz(make([]byte, MaxFileBytes+1)),
		"not gzip":     base64.StdEncoding.EncodeToString([]byte("plain")),
		"not base64":   "!!!!",
		"empty":        "",
		"truncated":    gz([]byte("%PDF"))[:12],
		"broken magic": base64.StdEncoding.EncodeToString([]byte{0x1f, 0x8c, 8, 0}),
		// A lenient base64 decoder skips these characters and stops at the
		// first padding, so it would read a different file than the upload
		"stray characters":   "!" + gz([]byte("%PDF")),
		"data after padding": gz([]byte("%PDF")) + "YWJj",
		"zeros after gzip": func() string {
			raw, _ := base64.StdEncoding.DecodeString(gz([]byte("%PDF")))
			return base64.StdEncoding.EncodeToString(append(raw, 0, 0, 1))
		}(),
	} {
		if _, err := DecodeUpload("a.pdf", content); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
