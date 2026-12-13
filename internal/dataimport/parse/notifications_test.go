package parse

import (
	"reflect"
	"testing"
)

func parsePow(t *testing.T, text string) Notifications {
	t.Helper()
	result, err := NotificationFile(encode(t, text))
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestParseNotificationsEntries(t *testing.T) {
	result := parsePow(t, "Header line 1\nHeader line 2\n#\nFooter line 1\nFooter line 2\n#\n"+
		"W00162#hoa1-hoa1-00000-00001M#1#Koszta zarządu#1#szt.#245#245,00\n"+
		"W00162#hoa1-hoa1-00000-00001M#2#Zarządzanie#1#szt#73#73,00")
	if len(result.Entries) != 2 {
		t.Fatalf("entries: %+v", result.Entries)
	}
	e := result.Entries[0]
	if e.ExternalID != "W00162" || e.ApartmentCode != "hoa1-hoa1-00000-00001M" || e.LineNo != 1 || e.Description != "Koszta zarządu" ||
		e.Unit != "szt." || decimalText(e.Quantity) != "1" || decimalText(e.UnitPrice) != "245" || decimalText(e.TotalAmount) != "245" {
		t.Errorf("entry: %+v", e)
	}

	result = parsePow(t, "#\n#\nW00001#SYM17-SYM17-00000-00001M#1#Zarządzanie#45,89#m2#1,2300#56,44")
	e = result.Entries[0]
	if len(result.Entries) != 1 || e.Quantity.StringFixed(2) != "45.89" || e.UnitPrice.StringFixed(4) != "1.2300" || e.TotalAmount.StringFixed(2) != "56.44" {
		t.Errorf("decimals: %+v", result.Entries)
	}
}

func TestParseNotificationsSections(t *testing.T) {
	row := "W00162#hoa1-hoa1-00000-00001M#1#Test#1#szt#100#100,00"
	cases := []struct {
		name           string
		text           string
		header, footer []string
		entries        int
	}{
		{"header", "Header line 1\nHeader line 2\n#\n#\n" + row, []string{"Header line 1", "Header line 2"}, []string{}, 1},
		{"CR-only footer", "#\rFooter line 1\rFooter line 2\r#\r" + row, []string{}, []string{"Footer line 1", "Footer line 2"}, 1},
		{"footer", "#\nFooter line 1\nFooter line 2\n#\n" + row, []string{}, []string{"Footer line 1", "Footer line 2"}, 1},
		{"adjacent separators", "#\n#\n" + row, []string{}, []string{}, 1},
		{"empty file", "", []string{}, []string{}, 0},
	}
	for _, c := range cases {
		result := parsePow(t, c.text)
		if !reflect.DeepEqual(result.Header, c.header) || !reflect.DeepEqual(result.Footer, c.footer) || len(result.Entries) != c.entries {
			t.Errorf("%s: %+v", c.name, result)
		}
	}
}

func TestParseNotificationsSkipsShortRows(t *testing.T) {
	result := parsePow(t, "Header\n\n#\nFooter\n\n#\n\nno separators here\n"+
		"W00162#APT#1#Za mało pól\n"+
		"W00162#APT#3#Poprawny#1#szt#100#100,00")
	if !reflect.DeepEqual(result.Header, []string{"Header"}) || !reflect.DeepEqual(result.Footer, []string{"Footer"}) ||
		len(result.Entries) != 1 || result.Entries[0].LineNo != 3 {
		t.Errorf("result: %+v", result)
	}
}

func TestParseNotificationsUnreadableAmountFailsTheFile(t *testing.T) {
	_, err := NotificationFile(encode(t, "#\n#\nW1#APT#1#Opis#abc#szt#1#1"))
	if err == nil || err.Error() != "[DecimalError] Invalid argument: abc" {
		t.Errorf("err: %v", err)
	}
}
