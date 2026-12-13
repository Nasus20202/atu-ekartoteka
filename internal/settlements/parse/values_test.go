package parse

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePrintedDate(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{"30/09/2022": "2022-09-30", "29/02/2024": "2024-02-29", "01/01/0100": "0100-01-01"} {
		got, ok := parsePrintedDate(value)
		assert.True(t, ok, "%s: %q %v", value, got, ok)
		assert.Equal(t, want, got, "%s: %q %v", value, got, ok)
	}
	// time.Date maps the years 0 to 99 to 1900 to 1999; firstFullYear refuses them first
	for _, value := range []string{"31/02/2022", "29/02/2023", "00/01/2022", "01/13/2022", "01/01/0099"} {
		got, ok := parsePrintedDate(value)
		assert.False(t, ok, "%s: accepted as %q", value, got)
	}
}

func TestPatternsMatchNormalisedRows(t *testing.T) {
	t.Parallel()
	// rowText turns every Unicode space into a plain space, so the patterns
	// only need \s and \S.
	normalised := func(text string) string {
		return rowText([]Item{{Text: text}})
	}
	m := utilityOwner.FindStringSubmatch(normalised("Klient:\u00a0Kowalska Anna"))
	assert.NotNil(t, m, "NBSP after the label: %q", m)
	assert.Equal(t, "Kowalska Anna", m[1], "NBSP after the label: %q", m)
	m = utilityApartment.FindStringSubmatch(normalised("Lokal: A\u2003Nazwa:x"))
	assert.NotNil(t, m, "em space between columns: %q", m)
	assert.Equal(t, "A", m[1], "em space between columns: %q", m)
	assert.True(t, utilityApartment.MatchString(normalised("Lokal: A\u0085Nazwa:x")), "U+0085 separates the columns once normalised")
	m = utilityService.FindStringSubmatch(normalised("Usługa:a\u2028b"))
	assert.NotNil(t, m, "line separator: %q", m)
	assert.Equal(t, "a b", m[1], "line separator: %q", m)
	m = utilitySummary.FindStringSubmatch("CW : 1 - 1 = 0 0")
	assert.NotNil(t, m, "summary code: %q", m)
	assert.Equal(t, "CW ", m[1], "summary code: %q", m)
}

func gz(data []byte) string {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	_, _ = w.Write(data)
	_ = w.Close()
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

func TestDecodeUpload(t *testing.T) {
	t.Parallel()
	got, err := DecodeUpload("a.pdf", gz([]byte("%PDF")))
	require.NoError(t, err, "%+v %v", got, err)
	assert.Equal(t, "a.pdf", got.FileName, "%+v %v", got, err)
	assert.Equal(t, "%PDF", string(got.Data), "%+v %v", got, err)
	got, err = DecodeUpload("a.pdf", gz(make([]byte, MaxFileBytes)))
	require.NoError(t, err, "a file of the limit")
	assert.Len(t, got.Data, MaxFileBytes, "a file of the limit")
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
		_, err := DecodeUpload("a.pdf", content)
		require.Error(t, err, "%s: accepted", name)
	}
}
