package users

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
)

func TestIsNameInputValid(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]bool{"": true, "null": true, `""`: true, `"Jan Kowalski"`: true, "42": false, "true": false, "{}": false, `["Jan"]`: false} {
		got := IsNameInputValid(json.RawMessage(raw))
		assert.Equal(t, want, got, "%q = %v", raw, got)
	}
}

func TestDtoOmitsApartmentsUnlessLoaded(t *testing.T) {
	t.Parallel()
	encode := func(source DtoSource) map[string]any {
		encoded, _ := json.Marshal(ToDto(source))
		var fields map[string]any
		_ = json.Unmarshal(encoded, &fields)
		return fields
	}
	_, present := encode(DtoSource{})["apartments"]
	assert.False(t, present, "apartments are omitted when not loaded")
	got, present := encode(DtoSource{Apartments: []apartments.Apartment{}})["apartments"]
	assert.True(t, present, "an empty list is kept as []: %v", got)
	assert.Equal(t, 0, len(got.([]any)), "an empty list is kept as []: %v", got)
}

func TestIsAccountStatus(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]bool{"PENDING": true, "APPROVED": true, "REJECTED": true, "approved": false, "": false, "ADMIN": false} {
		assert.Equal(t, want, IsAccountStatus(value), "%q", value)
	}
}
