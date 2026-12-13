package validate

import (
	"reflect"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

func TestReadRequest(t *testing.T) {
	got, ok := ReadRequest([]byte(`{"files":[{"name":"a.pdf","content":"eA=="}]}`))
	want := Request{
		Files:         []settlements.EncodedFile{{Name: "a.pdf", Content: "eA=="}},
		Confirmations: []settlements.Confirmation{},
	}
	if !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("defaults: %+v %v", got, ok)
	}
	got, ok = ReadRequest([]byte(`{"files":[{"name":"a.pdf","content":"","extra":1}],"confirmations":[{"key":"k","reason":"replace"}],"cleanImport":true,"skipValidation":false}`))
	if !ok || !got.Options.CleanImport || got.Options.SkipValidation || got.Confirmations[0] != (settlements.Confirmation{Key: "k", Reason: settlements.ConfirmReplace}) {
		t.Errorf("full: %+v %v", got, ok)
	}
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
		if _, ok := ReadRequest([]byte(body)); ok {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestFitsColumn(t *testing.T) {
	for _, c := range []struct {
		value  string
		column Column
		want   bool
	}{
		{"9999999999.9999", ColumnAmount, true}, {"10000000000", ColumnAmount, false}, {"1.00001", ColumnAmount, false},
		{"1.000010", ColumnAmount, false}, {"1.000000", ColumnCoefficient, true}, {"999.9999", ColumnCoefficient, true},
		{"1000", ColumnCoefficient, false}, {"0.123456", ColumnQuantity, true}, {"0.1234", ColumnReading, false},
	} {
		if got := FitsColumn(mustDecimal(c.value), c.column); got != c.want {
			t.Errorf("%s in %d: %v", c.value, c.column, got)
		}
	}
}

func mustDecimal(value string) decimal.Decimal { return decimal.RequireFromString(value) }
