package parse

import (
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"golang.org/x/text/encoding/charmap"
)

var discard = zap.NewNop()

// encode is iconv.encode(text, 'iso-8859-2').
func encode(t *testing.T, text string) []byte {
	t.Helper()
	out, err := charmap.ISO8859_2.NewEncoder().Bytes([]byte(text))
	require.NoError(t, err)
	return out
}

func iso(value *time.Time) string {
	if value == nil {
		return "<nil>"
	}
	return value.UTC().Format("2006-01-02T15:04:05.000Z")
}

func decimalText(d decimal.Decimal) string { return d.String() }
