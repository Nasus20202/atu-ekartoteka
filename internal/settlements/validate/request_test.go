package validate

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func TestReadRequest(t *testing.T) {
	t.Parallel()
	got, ok := ReadRequest([]byte(`{"files":[{"name":"a.pdf","content":"eA=="}]}`))
	want := Request{
		Files:         []settlements.EncodedFile{{Name: "a.pdf", Content: "eA=="}},
		Confirmations: []settlements.Confirmation{},
	}
	assert.True(t, ok, "defaults: %+v %v", got, ok)
	assert.Equal(t, want, got, "defaults: %+v %v", got, ok)
	got, ok = ReadRequest([]byte(`{"files":[{"name":"a.pdf","content":"","extra":1}],"confirmations":[{"key":"k","reason":"replace"}],"cleanImport":true,"skipValidation":false}`))
	assert.True(t, ok, "full: %+v %v", got, ok)
	assert.True(t, got.Options.CleanImport, "full: %+v %v", got, ok)
	assert.False(t, got.Options.SkipValidation, "full: %+v %v", got, ok)
	assert.Equal(t, (settlements.Confirmation{Key: "k", Reason: settlements.ConfirmReplace}), got.Confirmations[0], "full: %+v %v", got, ok)
	for name, body := range map[string]string{
		"not JSON":             `{`,
		"null":                 `null`,
		"a string":             `"x"`,
		"an array":             `[]`,
		"no files":             `{}`,
		"empty files":          `{"files":[]}`,
		"files not a list":     `{"files":{}}`,
		"a file without name":  `{"files":[{"content":"x"}]}`,
		"an empty name":        `{"files":[{"name":"","content":"x"}]}`,
		"content not a string": `{"files":[{"name":"a","content":1}]}`,
		"a file as null":       `{"files":[null]}`,
		"an unknown reason":    `{"files":[{"name":"a","content":"x"}],"confirmations":[{"key":"k","reason":"other"}]}`,
		"a key not a string":   `{"files":[{"name":"a","content":"x"}],"confirmations":[{"key":1,"reason":"replace"}]}`,
		"confirmations null":   `{"files":[{"name":"a","content":"x"}],"confirmations":null}`,
		"a string flag":        `{"files":[{"name":"a","content":"x"}],"cleanImport":"true"}`,
		"a null flag":          `{"files":[{"name":"a","content":"x"}],"skipValidation":null}`,
	} {
		_, ok := ReadRequest([]byte(body))
		assert.False(t, ok, "%s: accepted", name)
	}
}

func TestFitsColumn(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		value  string
		column Column
		want   bool
	}{
		{"9999999999.9999", ColumnAmount, true}, {"10000000000", ColumnAmount, false}, {"1.00001", ColumnAmount, false},
		{"1.000010", ColumnAmount, false}, {"1.000000", ColumnCoefficient, true}, {"999.9999", ColumnCoefficient, true},
		{"1000", ColumnCoefficient, false}, {"0.123456", ColumnQuantity, true}, {"0.1234", ColumnReading, false},
	} {
		got := FitsColumn(mustDecimal(c.value), c.column)
		assert.Equal(t, c.want, got, "%s in %d: %v", c.value, c.column, got)
	}
}

func mustDecimal(value string) decimal.Decimal { return decimal.RequireFromString(value) }
