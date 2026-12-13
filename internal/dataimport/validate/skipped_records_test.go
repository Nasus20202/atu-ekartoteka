package validate

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
)

var (
	lease        = RecordRef{"N00001", "HOA-STELES"}
	formerOwner  = RecordRef{"W00097", "HOA-00009M"}
	currentOwner = RecordRef{"W00513", "HOA-00009M"}
	skippedMap   = map[string]string{"W00513#HOA-00009M": "apt-1"}
)

func repeat(ref RecordRef, n int) []RecordRef {
	refs := make([]RecordRef, n)
	for i := range refs {
		refs[i] = ref
	}
	return refs
}

func TestSkippedRecordWarnings(t *testing.T) {
	got := SkippedRecordWarnings(skippedMap, SkippedRecordSources{
		Charges: []RecordRef{lease, lease, currentOwner}, Notifications: []RecordRef{lease}, Payments: []RecordRef{lease, currentOwner},
	})
	want := []dataimport.ImportWarning{{
		Kind: dataimport.WarningSkippedRecords, ApartmentExternalID: "HOA-STELES",
		Message: "Pominięto 2 naliczenia, 1 powiadomienie, 1 wpłatę dla N00001: identyfikator nie oznacza właściciela (W), lokal nie jest importowany",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("lease: %+v", got)
	}
	got = SkippedRecordWarnings(skippedMap, SkippedRecordSources{Payments: []RecordRef{formerOwner, currentOwner}})
	if len(got) != 1 || got[0].Message != "Pominięto 1 wpłatę dla W00097: brak właściciela w lok.txt i w bazie" || got[0].ApartmentExternalID != "HOA-00009M" {
		t.Errorf("unknown owner: %+v", got)
	}
	if got := SkippedRecordWarnings(skippedMap, SkippedRecordSources{Charges: []RecordRef{currentOwner}, Payments: []RecordRef{currentOwner}}); len(got) != 0 {
		t.Errorf("all imported: %+v", got)
	}
	empty := SkippedRecordWarnings(skippedMap, SkippedRecordSources{})
	if out, _ := json.Marshal(empty); string(out) != "[]" {
		t.Errorf("no sources: %s", out)
	}
	got = SkippedRecordWarnings(skippedMap, SkippedRecordSources{Charges: repeat(lease, 10), Payments: repeat(lease, 5)})
	if !strings.Contains(got[0].Message, "Pominięto 10 naliczeń, 5 wpłat") {
		t.Errorf("plural: %s", got[0].Message)
	}
}

func TestConfirmedChargeRemovals(t *testing.T) {
	if got := ConfirmedChargeRemovals(json.RawMessage(`{"A":55,"B":1}`)); !reflect.DeepEqual(got, map[string]int{"A": 55, "B": 1}) {
		t.Errorf("positive: %v", got)
	}
	for _, raw := range []string{`{"A":0}`, `{"A":-3}`, `{"A":1.5}`, `{"A":"55"}`, `{"A":null}`, `"55"`, `[55]`, `null`, ``, `{"A":true}`} {
		if got := ConfirmedChargeRemovals(json.RawMessage(raw)); len(got) != 0 {
			t.Errorf("%s: %v", raw, got)
		}
	}
	if got := ConfirmedChargeRemovals(json.RawMessage(`{"A":1e3}`)); got["A"] != 1000 {
		t.Errorf("exponent: %v", got)
	}
}
