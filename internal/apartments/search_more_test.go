package apartments

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildSearchSlashAndPlainVariants(t *testing.T) {
	t.Parallel()
	// Building/number only: no address part to read.
	s := BuildSearch("17/12")
	assert.Equal(t, "12", s.NumberContains, "17/12 = %+v", s)
	assert.Equal(t, 1, len(s.BuildingAnyOf), "17/12 = %+v", s)
	assert.Equal(t, FieldBuilding, s.BuildingAnyOf[0][0].Field, "17/12 = %+v", s)
	// Leading slash: number only.
	s = BuildSearch("/12")
	assert.Equal(t, "12", s.NumberContains, "/12 = %+v", s)
	assert.Equal(t, 0, len(s.BuildingAnyOf), "/12 = %+v", s)
	// Trailing slash: building only, empty number.
	s = BuildSearch("17/")
	assert.Equal(t, "", s.NumberContains, "17/ = %+v", s)
	assert.NotEqual(t, 0, len(s.BuildingAnyOf), "17/ = %+v", s)
	// Plain two-word text also reads as address + building.
	s = BuildSearch("Lipowa 5")
	foundPair := false
	for _, match := range s.Any {
		if len(match) == 2 && match[0].Field == FieldAddress && match[1].Field == FieldBuilding {
			foundPair = true
		}
	}
	assert.True(t, foundPair, "Lipowa 5 = %+v, want an address+building match", s.Any)
	// A single word has no space to split on.
	s = BuildSearch("Lipowa")
	for _, match := range s.Any {
		assert.Equal(t, 1, len(match), "Lipowa = %+v, want only single-field matches", s.Any)
	}
	assert.False(t, s.IsEmpty(), "non-empty search reported empty")
}
