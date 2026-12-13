package apartments

import "testing"

func TestBuildSearchSlashAndPlainVariants(t *testing.T) {
	// Building/number only: no address part to read.
	s := BuildSearch("17/12")
	if s.NumberContains != "12" || len(s.BuildingAnyOf) != 1 || s.BuildingAnyOf[0][0].Field != FieldBuilding {
		t.Errorf("17/12 = %+v", s)
	}
	// Leading slash: number only.
	s = BuildSearch("/12")
	if s.NumberContains != "12" || len(s.BuildingAnyOf) != 0 {
		t.Errorf("/12 = %+v", s)
	}
	// Trailing slash: building only, empty number.
	s = BuildSearch("17/")
	if s.NumberContains != "" || len(s.BuildingAnyOf) == 0 {
		t.Errorf("17/ = %+v", s)
	}
	// Plain two-word text also reads as address + building.
	s = BuildSearch("Lipowa 5")
	foundPair := false
	for _, match := range s.Any {
		if len(match) == 2 && match[0].Field == FieldAddress && match[1].Field == FieldBuilding {
			foundPair = true
		}
	}
	if !foundPair {
		t.Errorf("Lipowa 5 = %+v, want an address+building match", s.Any)
	}
	// A single word has no space to split on.
	s = BuildSearch("Lipowa")
	for _, match := range s.Any {
		if len(match) != 1 {
			t.Errorf("Lipowa = %+v, want only single-field matches", s.Any)
		}
	}
	if s.IsEmpty() {
		t.Error("non-empty search reported empty")
	}
}
