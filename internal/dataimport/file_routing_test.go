package dataimport

import (
	"reflect"
	"testing"
)

func TestTxtFileField(t *testing.T) {
	cases := map[string]FileField{
		"lok.txt": FieldLok, "lok_2026.txt": FieldLok, "nal_czynsz.txt": FieldCharges,
		"nal_czynsztest.txt": FieldCharges, "pow_czynsz_10.txt": FieldNotifications,
		"wplaty_2026.txt": FieldPayments, "WPLATY_2026.TXT": FieldPayments,
	}
	for name, want := range cases {
		if got, ok := TxtFileField(name); !ok || got != want {
			t.Errorf("%s: %q %v", name, got, ok)
		}
	}
	for _, name := range []string{"notatki.txt", "wplaty_2026.csv", "lok.txt.bak", "x_wplaty.txt"} {
		if got, ok := TxtFileField(name); ok {
			t.Errorf("%s routed to %s", name, got)
		}
	}
}

func TestIsKnownFile(t *testing.T) {
	for _, name := range []string{"lok.txt", "nal_czynsz.txt", "pow_czynsz.txt", "wplaty.txt", "lokal_ost_wys.wmb", "custom.wmb"} {
		if !IsKnownFile(name) {
			t.Errorf("%s unknown", name)
		}
	}
	for _, name := range []string{"invalid.csv", "data.xlsx", "lok.txt.bak"} {
		if IsKnownFile(name) {
			t.Errorf("%s known", name)
		}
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
		if len(errors) != 0 || len(groups) != 1 || groups[0].HoaID != "HOA001" || !reflect.DeepEqual(*groups[0].Group, c.want) {
			t.Errorf("%s: %+v %+v", c.name, groups, errors)
		}
	}
}

func TestGroupFilesByHOASeparatesHOAs(t *testing.T) {
	groups, _ := groupOf(t, "HOA002/lokal_ost_wys.wmb", "HOA001/lokal_ost_wys.wmb", "HOA002/lok.txt")
	if len(groups) != 2 || groups[0].HoaID != "HOA002" || groups[1].HoaID != "HOA001" || len(groups[0].Group.LokFiles) != 1 {
		t.Errorf("groups: %+v", groups)
	}
}

func TestGroupFilesByHOAErrors(t *testing.T) {
	groups, errors := groupOf(t, "lokal_ost_wys.wmb", "HOA001/notatki.txt")
	if len(groups) != 0 || len(errors) != 2 {
		t.Fatalf("groups %+v errors %+v", groups, errors)
	}
	if *errors[0].File != "lokal_ost_wys.wmb" || errors[0].Message != "Nieprawidłowa struktura pliku: lokal_ost_wys.wmb. Oczekiwano {ID_WSPÓLNOTY}/lok.txt" {
		t.Errorf("structure error: %+v", errors[0])
	}
	if errors[1].Kind != ErrorFileError || *errors[1].File != "HOA001/notatki.txt" || errors[1].Message != "Nieznany plik: notatki.txt" {
		t.Errorf("unknown file: %+v", errors[1])
	}
}
