package validate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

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
	t.Parallel()
	got := SkippedRecordWarnings(skippedMap, SkippedRecordSources{
		Charges: []RecordRef{lease, lease, currentOwner}, Notifications: []RecordRef{lease}, Payments: []RecordRef{lease, currentOwner},
	})
	want := []dataimport.ImportWarning{{
		Kind: dataimport.WarningSkippedRecords, ApartmentExternalID: "HOA-STELES",
		Message: "Pominięto 2 naliczenia, 1 powiadomienie, 1 wpłatę dla N00001: identyfikator nie oznacza właściciela (W), lokal nie jest importowany",
	}}
	assert.Equal(t, want, got, "lease: %+v", got)
	got = SkippedRecordWarnings(skippedMap, SkippedRecordSources{Payments: []RecordRef{formerOwner, currentOwner}})
	assert.Equal(t, 1, len(got), "unknown owner: %+v", got)
	assert.Equal(t, "Pominięto 1 wpłatę dla W00097: brak właściciela w lok.txt i w bazie", got[0].Message, "unknown owner: %+v", got)
	assert.Equal(t, "HOA-00009M", got[0].ApartmentExternalID, "unknown owner: %+v", got)
	got = SkippedRecordWarnings(skippedMap, SkippedRecordSources{Charges: []RecordRef{currentOwner}, Payments: []RecordRef{currentOwner}})
	assert.Equal(t, 0, len(got), "all imported: %+v", got)
	empty := SkippedRecordWarnings(skippedMap, SkippedRecordSources{})
	out, _ := json.Marshal(empty)
	assert.Equal(t, "[]", string(out), "no sources: %s", out)
	got = SkippedRecordWarnings(skippedMap, SkippedRecordSources{Charges: repeat(lease, 10), Payments: repeat(lease, 5)})
	assert.True(t, strings.Contains(got[0].Message, "Pominięto 10 naliczeń, 5 wpłat"), "plural: %s", got[0].Message)
}

func TestConfirmedChargeRemovals(t *testing.T) {
	t.Parallel()
	got := ConfirmedChargeRemovals(json.RawMessage(`{"A":55,"B":1}`))
	assert.Equal(t, map[string]int{"A": 55, "B": 1}, got, "positive: %v", got)
	for _, raw := range []string{`{"A":0}`, `{"A":-3}`, `{"A":1.5}`, `{"A":"55"}`, `{"A":null}`, `"55"`, `[55]`, `null`, ``, `{"A":true}`} {
		got := ConfirmedChargeRemovals(json.RawMessage(raw))
		assert.Equal(t, 0, len(got), "%s: %v", raw, got)
	}
	got = ConfirmedChargeRemovals(json.RawMessage(`{"A":1e3}`))
	assert.Equal(t, 1000, got["A"], "exponent: %v", got)
}
