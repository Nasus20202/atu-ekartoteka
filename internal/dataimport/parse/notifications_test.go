package parse

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func parsePow(t *testing.T, text string) Notifications {
	t.Helper()
	result, err := NotificationFile(encode(t, text))
	require.NoError(t, err)
	return result
}

func TestParseNotificationsEntries(t *testing.T) {
	t.Parallel()
	result := parsePow(t, "Header line 1\nHeader line 2\n#\nFooter line 1\nFooter line 2\n#\n"+
		"W00162#hoa1-hoa1-00000-00001M#1#Koszta zarządu#1#szt.#245#245,00\n"+
		"W00162#hoa1-hoa1-00000-00001M#2#Zarządzanie#1#szt#73#73,00")
	require.Equal(t, 2, len(result.Entries), "entries: %+v", result.Entries)
	e := result.Entries[0]
	assert.Equal(t, "W00162", e.ExternalID, "entry: %+v", e)
	assert.Equal(t, "hoa1-hoa1-00000-00001M", e.ApartmentCode, "entry: %+v", e)
	assert.Equal(t, 1, e.LineNo, "entry: %+v", e)
	assert.Equal(t, "Koszta zarządu", e.Description, "entry: %+v", e)
	assert.Equal(t, "szt.", e.Unit, "entry: %+v", e)
	assert.Equal(t, "1", decimalText(e.Quantity), "entry: %+v", e)
	assert.Equal(t, "245", decimalText(e.UnitPrice), "entry: %+v", e)
	assert.Equal(t, "245", decimalText(e.TotalAmount), "entry: %+v", e)

	result = parsePow(t, "#\n#\nW00001#SYM17-SYM17-00000-00001M#1#Zarządzanie#45,89#m2#1,2300#56,44")
	e = result.Entries[0]
	assert.Equal(t, 1, len(result.Entries), "decimals: %+v", result.Entries)
	assert.Equal(t, "45.89", e.Quantity.StringFixed(2), "decimals: %+v", result.Entries)
	assert.Equal(t, "1.2300", e.UnitPrice.StringFixed(4), "decimals: %+v", result.Entries)
	assert.Equal(t, "56.44", e.TotalAmount.StringFixed(2), "decimals: %+v", result.Entries)
}

func TestParseNotificationsSections(t *testing.T) {
	t.Parallel()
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
		assert.Equal(t, c.header, result.Header, "%s: %+v", c.name, result)
		assert.Equal(t, c.footer, result.Footer, "%s: %+v", c.name, result)
		assert.Equal(t, c.entries, len(result.Entries), "%s: %+v", c.name, result)
	}
}

func TestParseNotificationsSkipsShortRows(t *testing.T) {
	t.Parallel()
	result := parsePow(t, "Header\n\n#\nFooter\n\n#\n\nno separators here\n"+
		"W00162#APT#1#Za mało pól\n"+
		"W00162#APT#3#Poprawny#1#szt#100#100,00")
	assert.Equal(t, []string{"Header"}, result.Header, "result: %+v", result)
	assert.Equal(t, []string{"Footer"}, result.Footer, "result: %+v", result)
	assert.Equal(t, 1, len(result.Entries), "result: %+v", result)
	assert.Equal(t, 3, result.Entries[0].LineNo, "result: %+v", result)
}

func TestParseNotificationsUnreadableAmountFailsTheFile(t *testing.T) {
	t.Parallel()
	_, err := NotificationFile(encode(t, "#\n#\nW1#APT#1#Opis#abc#szt#1#1"))
	assert.NotNil(t, err, "err: %v", err)
	assert.Equal(t, "[DecimalError] Invalid argument: abc", err.Error(), "err: %v", err)
}
