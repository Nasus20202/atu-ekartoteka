package users

import (
	"encoding/json"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
)

func TestIsNameInputValid(t *testing.T) {
	for raw, want := range map[string]bool{"": true, "null": true, `""`: true, `"Jan Kowalski"`: true, "42": false, "true": false, "{}": false, `["Jan"]`: false} {
		if got := IsNameInputValid(json.RawMessage(raw)); got != want {
			t.Errorf("%q = %v", raw, got)
		}
	}
}

func TestDtoOmitsApartmentsUnlessLoaded(t *testing.T) {
	encode := func(source DtoSource) map[string]any {
		encoded, _ := json.Marshal(ToDto(source))
		var fields map[string]any
		_ = json.Unmarshal(encoded, &fields)
		return fields
	}
	if _, present := encode(DtoSource{})["apartments"]; present {
		t.Error("apartments are omitted when not loaded")
	}
	if got, present := encode(DtoSource{Apartments: []apartments.Apartment{}})["apartments"]; !present || len(got.([]any)) != 0 {
		t.Errorf("an empty list is kept as []: %v", got)
	}
}

func TestIsAccountStatus(t *testing.T) {
	for value, want := range map[string]bool{"PENDING": true, "APPROVED": true, "REJECTED": true, "approved": false, "": false, "ADMIN": false} {
		if IsAccountStatus(value) != want {
			t.Errorf("%q", value)
		}
	}
}
