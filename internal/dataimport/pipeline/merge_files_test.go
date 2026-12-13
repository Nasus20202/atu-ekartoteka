package pipeline

import (
	"reflect"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

type rec struct{ id string }

func byID(r rec) string { return r.id }

func recs(ids ...string) []rec {
	result := []rec{}
	for _, id := range ids {
		result = append(result, rec{id})
	}
	return result
}

func messages(errors []dataimport.ImportErrorItem) []string {
	result := []string{}
	for _, err := range errors {
		result = append(result, err.Message)
	}
	return result
}

func TestMergeParsedFiles(t *testing.T) {
	cases := []struct {
		name  string
		files []ParsedFile[rec]
		want  []string
	}{
		{"no shared records", []ParsedFile[rec]{{"wplaty1.txt", recs("a", "b")}, {"wplaty2.txt", recs("c")}}, []string{}},
		{"record in two files", []ParsedFile[rec]{{"wplaty1.txt", recs("a", "b")}, {"wplaty2.txt", recs("b", "c")}},
			[]string{"Zduplikowane rekordy w plikach wplaty1.txt i wplaty2.txt (1): b"}},
		{"repeated inside one file", []ParsedFile[rec]{{"lok.txt", recs("a", "a")}}, []string{}},
		{"long list", []ParsedFile[rec]{{"a.txt", recs("1", "2", "3", "4", "5", "6")}, {"b.txt", recs("1", "2", "3", "4", "5", "6")}},
			[]string{"Zduplikowane rekordy w plikach a.txt i b.txt (6): 1, 2, 3, 4, 5, …"}},
		{"pairs in order", []ParsedFile[rec]{{"a.txt", recs("1", "2")}, {"b.txt", recs("2")}, {"c.txt", recs("1", "2")}},
			[]string{"Zduplikowane rekordy w plikach a.txt i b.txt (1): 2", "Zduplikowane rekordy w plikach a.txt i c.txt (2): 1, 2"}},
	}
	for _, c := range cases {
		merged := MergeParsedFiles(c.files, byID)
		if got := messages(merged.Errors); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %q", c.name, got)
		}
	}
	merged := MergeParsedFiles(cases[0].files, byID)
	if !reflect.DeepEqual(merged.Entries, recs("a", "b", "c")) {
		t.Errorf("entries: %v", merged.Entries)
	}
}
