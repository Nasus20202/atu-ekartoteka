package dataimport

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
)

func TestTxtFileField(t *testing.T) {
	t.Parallel()
	cases := map[string]FileField{
		"lok.txt": FieldLok, "lok_2026.txt": FieldLok, "nal_czynsz.txt": FieldCharges,
		"nal_czynsztest.txt": FieldCharges, "pow_czynsz_10.txt": FieldNotifications,
		"wplaty_2026.txt": FieldPayments, "WPLATY_2026.TXT": FieldPayments,
	}
	for name, want := range cases {
		got, ok := TxtFileField(name)
		assert.True(t, ok, "%s: %q %v", name, got, ok)
		assert.Equal(t, want, got, "%s: %q %v", name, got, ok)
	}
	for _, name := range []string{"notatki.txt", "wplaty_2026.csv", "lok.txt.bak", "x_wplaty.txt"} {
		got, ok := TxtFileField(name)
		assert.False(t, ok, "%s routed to %s", name, got)
	}
}

func TestIsKnownFile(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"lok.txt", "nal_czynsz.txt", "pow_czynsz.txt", "wplaty.txt", "lokal_ost_wys.wmb", "custom.wmb"} {
		assert.True(t, IsKnownFile(name), "%s unknown", name)
	}
	for _, name := range []string{"invalid.csv", "data.xlsx", "lok.txt.bak"} {
		assert.False(t, IsKnownFile(name), "%s known", name)
	}
}

func files(names ...string) []File {
	result := []File{}
	for _, name := range names {
		result = append(result, File{Name: name})
	}
	return result
}

func groupOf(t *testing.T, names ...string) ([]HOAFiles, []ImportError) {
	t.Helper()
	errors := []ImportError{}
	return GroupFilesByHOA(files(names...), &errors), errors
}

func TestGroupFilesByHOARouting(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		files []string
		want  ImportFileGroup
	}{
		{"suffixed txt", []string{"HOA001/wplaty_2026.txt", "HOA001/nal_czynsztest.txt"},
			ImportFileGroup{PaymentsFiles: files("HOA001/wplaty_2026.txt"), ChargesFiles: files("HOA001/nal_czynsztest.txt")}},
		{"several of one kind", []string{"HOA001/wplaty1.txt", "HOA001/wplaty2.txt"},
			ImportFileGroup{PaymentsFiles: files("HOA001/wplaty1.txt", "HOA001/wplaty2.txt")}},
		{"lokal wmb", []string{"HOA001/lokal_ost_wys.wmb"}, ImportFileGroup{ApartmentsWmbFiles: files("HOA001/lokal_ost_wys.wmb")}},
		{"nalicz wmb", []string{"HOA001/nalicz_ost_wys.wmb"}, ImportFileGroup{ChargesWmbFiles: files("HOA001/nalicz_ost_wys.wmb")}},
		{"pow_czynsz wmb", []string{"HOA001/pow_czynsz_ost_wys.wmb"}, ImportFileGroup{NotificationsWmbFiles: files("HOA001/pow_czynsz_ost_wys.wmb")}},
		{"suffixed wmb", []string{"HOA001/lok2026.wmb", "HOA001/nal_czynsz_2026.wmb", "HOA001/POW_CZYNSZ_2026.WMB"},
			ImportFileGroup{ApartmentsWmbFiles: files("HOA001/lok2026.wmb"), ChargesWmbFiles: files("HOA001/nal_czynsz_2026.wmb"), NotificationsWmbFiles: files("HOA001/POW_CZYNSZ_2026.WMB")}},
		{"every wmb of a type", []string{"HOA001/lok2025.wmb", "HOA001/lok2026.wmb"}, ImportFileGroup{ApartmentsWmbFiles: files("HOA001/lok2025.wmb", "HOA001/lok2026.wmb")}},
		{"txt with wmb", []string{"HOA001/lok.txt", "HOA001/lokal_ost_wys.wmb"},
			ImportFileGroup{LokFiles: files("HOA001/lok.txt"), ApartmentsWmbFiles: files("HOA001/lokal_ost_wys.wmb")}},
		{"other wmb ignored", []string{"HOA001/inny_plik.wmb"}, ImportFileGroup{}},
	}
	for _, c := range cases {
		groups, errors := groupOf(t, c.files...)
		assert.Equal(t, 0, len(errors), "%s: %+v %+v", c.name, groups, errors)
		assert.Equal(t, 1, len(groups), "%s: %+v %+v", c.name, groups, errors)
		assert.Equal(t, "HOA001", groups[0].HoaID, "%s: %+v %+v", c.name, groups, errors)
		assert.Equal(t, c.want, *groups[0].Group, "%s: %+v %+v", c.name, groups, errors)
	}
}

func TestGroupFilesByHOASeparatesHOAs(t *testing.T) {
	t.Parallel()
	groups, _ := groupOf(t, "HOA002/lokal_ost_wys.wmb", "HOA001/lokal_ost_wys.wmb", "HOA002/lok.txt")
	assert.Equal(t, 2, len(groups), "groups: %+v", groups)
	assert.Equal(t, "HOA002", groups[0].HoaID, "groups: %+v", groups)
	assert.Equal(t, "HOA001", groups[1].HoaID, "groups: %+v", groups)
	assert.Equal(t, 1, len(groups[0].Group.LokFiles), "groups: %+v", groups)
}

func TestGroupFilesByHOAErrors(t *testing.T) {
	t.Parallel()
	groups, errors := groupOf(t, "lokal_ost_wys.wmb", "HOA001/notatki.txt")
	require.Equal(t, 0, len(groups), "groups %+v errors %+v", groups, errors)
	require.Equal(t, 2, len(errors), "groups %+v errors %+v", groups, errors)
	assert.Equal(t, "lokal_ost_wys.wmb", *errors[0].File, "structure error: %+v", errors[0])
	assert.Equal(t, "Nieprawidłowa struktura pliku: lokal_ost_wys.wmb. Oczekiwano {ID_WSPÓLNOTY}/lok.txt", errors[0].Message, "structure error: %+v", errors[0])
	assert.Equal(t, ErrorFileError, errors[1].Kind, "unknown file: %+v", errors[1])
	assert.Equal(t, "HOA001/notatki.txt", *errors[1].File, "unknown file: %+v", errors[1])
	assert.Equal(t, "Nieznany plik: notatki.txt", errors[1].Message, "unknown file: %+v", errors[1])
}
