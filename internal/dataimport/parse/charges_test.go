package parse

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func parseNal(t *testing.T, rows ...string) []ChargeEntry {
	t.Helper()
	entries, err := Charges(encode(t, strings.Join(rows, "\n")+"\n"), discard)
	require.NoError(t, err, "Charges: %v", err)
	return entries
}

func mustCharges(t *testing.T, content []byte) []ChargeEntry {
	t.Helper()
	entries, err := Charges(content, discard)
	require.NoError(t, err, "Charges: %v", err)
	return entries
}

const nalPrefix = "W00162#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#"

func TestParseChargesFields(t *testing.T) {
	t.Parallel()
	entries := parseNal(t, nalPrefix+"1#Zarządzanie Nieruchomością Wspólną#1#szt#73#73,00")
	require.Equal(t, 1, len(entries), "entries: %d", len(entries))
	e := entries[0]
	assert.Equal(t, "W00162", e.ID, "fields: %+v", e)
	assert.Equal(t, "hoa1-hoa1-00000-00001M", e.ApartmentExternalID, "fields: %+v", e)
	assert.Equal(t, "202501", e.Period, "fields: %+v", e)
	assert.Equal(t, 1, e.LineNo, "fields: %+v", e)
	assert.Equal(t, "Zarządzanie Nieruchomością Wspólną", e.Description, "fields: %+v", e)
	assert.Equal(t, "szt", e.Unit, "fields: %+v", e)
	assert.Equal(t, "1", decimalText(e.Quantity), "fields: %+v", e)
	assert.Equal(t, "73", decimalText(e.UnitPrice), "fields: %+v", e)
	assert.Equal(t, "73", decimalText(e.TotalAmount), "fields: %+v", e)
	from, to := time.Time(*e.DateFrom), time.Time(*e.DateTo)
	assert.NotNil(t, e.DateFrom, "dates: %v %v", from, to)
	assert.NotNil(t, e.DateTo, "dates: %v %v", from, to)
	assert.Equal(t, 2025, from.Year(), "dates: %v %v", from, to)
	assert.Equal(t, time.January, from.Month(), "dates: %v %v", from, to)
	assert.Equal(t, 1, from.Day(), "dates: %v %v", from, to)
	assert.Equal(t, 31, to.Day(), "dates: %v %v", from, to)
	assert.Equal(t, "Europe/Warsaw", from.Location().String(), "dates: %v %v", from, to)
}

func TestParseChargesAmounts(t *testing.T) {
	t.Parallel()
	e := parseNal(t, nalPrefix+"1#Test#1,5#szt#73,50#110,25")[0]
	assert.Equal(t, "1.5", decimalText(e.Quantity), "comma: %+v", e)
	assert.Equal(t, "73.5", decimalText(e.UnitPrice), "comma: %+v", e)
	assert.Equal(t, "110.25", decimalText(e.TotalAmount), "comma: %+v", e)
	e = parseNal(t, nalPrefix+"1#Test#1,42#szt#100,0725#142,10")[0]
	assert.Equal(t, "1.42", e.Quantity.StringFixed(2), "precision: %+v", e)
	assert.Equal(t, "100.0725", e.UnitPrice.StringFixed(4), "precision: %+v", e)
	assert.Equal(t, "142.10", e.TotalAmount.StringFixed(2), "precision: %+v", e)
	e = parseNal(t, nalPrefix+"1#Koszta zarządu - eksploatacja#1#szt.#245#245,00")[0]
	assert.Equal(t, "Koszta zarządu - eksploatacja", e.Description, "polish: %q", e.Description)
}

func TestParseChargesLines(t *testing.T) {
	t.Parallel()
	crlf := "W00164#KLO11-KLO11-00000-00004M#01/01/2025#31/01/2025#202501#39#Zarządzanie Nieruchomością Wspólną#1#szt#73#73,00\r\n" +
		"W00164#KLO11-KLO11-00000-00004M#01/01/2025#31/01/2025#202501#40#Koszta zarządu - eksploatacja#1#szt.#245#245,00\r\n"
	entries := mustCharges(t, encode(t, crlf))
	assert.Equal(t, 2, len(entries), "CRLF: %+v", entries)
	assert.Equal(t, "73", decimalText(entries[0].TotalAmount), "CRLF: %+v", entries)
	assert.Equal(t, "245", decimalText(entries[1].TotalAmount), "CRLF: %+v", entries)
	assert.Equal(t, "szt.", entries[1].Unit, "CRLF: %+v", entries)
	got := parseNal(t, "W00162#hoa1-hoa1-00000-00001M#01/01/2025")
	assert.Equal(t, 0, len(got), "too few fields: %+v", got)
	entries = parseNal(t,
		nalPrefix+"1#Test1#1#szt#73#73,00",
		"W00163#hoa1-hoa1-00000-00002M#01/01/2025#31/01/2025#202501#1#Test2#1#szt#73#73,00")
	assert.Equal(t, 2, len(entries), "multiple: %+v", entries)
	assert.Equal(t, "hoa1-hoa1-00000-00001M", entries[0].ApartmentExternalID, "multiple: %+v", entries)
	assert.Equal(t, "hoa1-hoa1-00000-00002M", entries[1].ApartmentExternalID, "multiple: %+v", entries)
	row := func(id string) string {
		return id + "#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#1#Styczen#1#szt#73#73,00"
	}
	got = mustCharges(t, encode(t, row("W1")+"\r"+row("W2")))
	assert.Equal(t, 2, len(got), "CR-only: %d", len(got))
}

func lineNos(entries []ChargeEntry) []int {
	result := []int{}
	for _, entry := range entries {
		result = append(result, entry.LineNo)
	}
	return result
}

func TestParseChargesSyntheticLineNumbers(t *testing.T) {
	t.Parallel()
	other := "W00163#hoa1-hoa1-00000-00002M#01/01/2025#31/01/2025#202501#"
	feb := "W00162#hoa1-hoa1-00000-00001M#01/02/2025#28/02/2025#202502#"
	cases := []struct {
		name string
		rows []string
		want []int
	}{
		{"same apartment", []string{nalPrefix + "1#Zarządzanie#1#szt#73#73,00", nalPrefix + "2#Eksploatacja#1#szt#245#245,00"}, []int{1, 2}},
		{"no duplicates", []string{nalPrefix + "1#Test1#1#szt#73#73,00", nalPrefix + "2#Test2#1#szt#73#73,00", other + "1#Test3#1#szt#73#73,00"}, []int{1, 2, 1}},
		{"duplicate", []string{nalPrefix + "1#Oryginal#1#szt#73#73,00", nalPrefix + "1#Duplikat#1#szt#73#73,00"}, []int{1, 1_000_001}},
		{"third duplicate", []string{nalPrefix + "1#Pierwsza#1#szt#73#73,00", nalPrefix + "1#Druga#1#szt#73#73,00", nalPrefix + "1#Trzecia#1#szt#73#73,00"}, []int{1, 1_000_001, 2_000_001}},
		{"different apartments", []string{nalPrefix + "1#ApartA#1#szt#73#73,00", other + "1#ApartB#1#szt#73#73,00"}, []int{1, 1}},
		{"different periods", []string{nalPrefix + "1#Styczen#1#szt#73#73,00", feb + "1#Luty#1#szt#73#73,00"}, []int{1, 1}},
	}
	for _, c := range cases {
		got := lineNos(parseNal(t, c.rows...))
		if !assert.Len(t, got, len(c.want), "%s: %v", c.name, got) {
			continue
		}
		for i := range got {
			if !assert.Equal(t, c.want[i], got[i], "%s: %v", c.name, got) {
				break
			}
		}
	}
}
