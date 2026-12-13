package parse

import (
	"strings"
	"testing"
	"time"
)

func parseNal(t *testing.T, rows ...string) []ChargeEntry {
	t.Helper()
	entries, err := Charges(encode(t, strings.Join(rows, "\n")+"\n"), discard)
	if err != nil {
		t.Fatalf("Charges: %v", err)
	}
	return entries
}

func mustCharges(t *testing.T, content []byte) []ChargeEntry {
	t.Helper()
	entries, err := Charges(content, discard)
	if err != nil {
		t.Fatalf("Charges: %v", err)
	}
	return entries
}

const nalPrefix = "W00162#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#"

func TestParseChargesFields(t *testing.T) {
	entries := parseNal(t, nalPrefix+"1#Zarządzanie Nieruchomością Wspólną#1#szt#73#73,00")
	if len(entries) != 1 {
		t.Fatalf("entries: %d", len(entries))
	}
	e := entries[0]
	if e.ID != "W00162" || e.ApartmentExternalID != "hoa1-hoa1-00000-00001M" || e.Period != "202501" || e.LineNo != 1 ||
		e.Description != "Zarządzanie Nieruchomością Wspólną" || e.Unit != "szt" ||
		decimalText(e.Quantity) != "1" || decimalText(e.UnitPrice) != "73" || decimalText(e.TotalAmount) != "73" {
		t.Errorf("fields: %+v", e)
	}
	from, to := time.Time(*e.DateFrom), time.Time(*e.DateTo)
	if e.DateFrom == nil || e.DateTo == nil || from.Year() != 2025 || from.Month() != time.January || from.Day() != 1 || to.Day() != 31 || from.Location().String() != "Europe/Warsaw" {
		t.Errorf("dates: %v %v", from, to)
	}
}

func TestParseChargesAmounts(t *testing.T) {
	e := parseNal(t, nalPrefix+"1#Test#1,5#szt#73,50#110,25")[0]
	if decimalText(e.Quantity) != "1.5" || decimalText(e.UnitPrice) != "73.5" || decimalText(e.TotalAmount) != "110.25" {
		t.Errorf("comma: %+v", e)
	}
	e = parseNal(t, nalPrefix+"1#Test#1,42#szt#100,0725#142,10")[0]
	if e.Quantity.StringFixed(2) != "1.42" || e.UnitPrice.StringFixed(4) != "100.0725" || e.TotalAmount.StringFixed(2) != "142.10" {
		t.Errorf("precision: %+v", e)
	}
	e = parseNal(t, nalPrefix+"1#Koszta zarządu - eksploatacja#1#szt.#245#245,00")[0]
	if e.Description != "Koszta zarządu - eksploatacja" {
		t.Errorf("polish: %q", e.Description)
	}
}

func TestParseChargesLines(t *testing.T) {
	crlf := "W00164#KLO11-KLO11-00000-00004M#01/01/2025#31/01/2025#202501#39#Zarządzanie Nieruchomością Wspólną#1#szt#73#73,00\r\n" +
		"W00164#KLO11-KLO11-00000-00004M#01/01/2025#31/01/2025#202501#40#Koszta zarządu - eksploatacja#1#szt.#245#245,00\r\n"
	entries := mustCharges(t, encode(t, crlf))
	if len(entries) != 2 || decimalText(entries[0].TotalAmount) != "73" || decimalText(entries[1].TotalAmount) != "245" || entries[1].Unit != "szt." {
		t.Errorf("CRLF: %+v", entries)
	}
	if got := parseNal(t, "W00162#hoa1-hoa1-00000-00001M#01/01/2025"); len(got) != 0 {
		t.Errorf("too few fields: %+v", got)
	}
	entries = parseNal(t,
		nalPrefix+"1#Test1#1#szt#73#73,00",
		"W00163#hoa1-hoa1-00000-00002M#01/01/2025#31/01/2025#202501#1#Test2#1#szt#73#73,00")
	if len(entries) != 2 || entries[0].ApartmentExternalID != "hoa1-hoa1-00000-00001M" || entries[1].ApartmentExternalID != "hoa1-hoa1-00000-00002M" {
		t.Errorf("multiple: %+v", entries)
	}
	row := func(id string) string {
		return id + "#hoa1-hoa1-00000-00001M#01/01/2025#31/01/2025#202501#1#Styczen#1#szt#73#73,00"
	}
	if got := mustCharges(t, encode(t, row("W1")+"\r"+row("W2"))); len(got) != 2 {
		t.Errorf("CR-only: %d", len(got))
	}
}

func lineNos(entries []ChargeEntry) []int {
	result := []int{}
	for _, entry := range entries {
		result = append(result, entry.LineNo)
	}
	return result
}

func TestParseChargesSyntheticLineNumbers(t *testing.T) {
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
		if len(got) != len(c.want) {
			t.Errorf("%s: %v", c.name, got)
			continue
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Errorf("%s: %v", c.name, got)
				break
			}
		}
	}
}
