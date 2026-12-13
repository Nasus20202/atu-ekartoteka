package apartments

import "testing"

func strPtr(s string) *string { return &s }

func TestBuildUnassignedGroups(t *testing.T) {
	rows := []UnassignedRow{
		{ID: "a1", Number: "1", Building: strPtr("A"), HoaID: "h1", HoaName: "One"},
		{ID: "a2", Number: "2", HoaID: "h1", HoaName: "One"},
		{ID: "a3", Number: "1", Building: strPtr("A"), HoaID: "h2", HoaName: "Two"},
	}
	assigned := []AddressKey{
		{HoaID: "h1", Building: strPtr("A"), Number: "1"},
		{HoaID: "h2", Number: "2"},
	}
	groups := BuildUnassignedGroups(rows, assigned)
	if len(groups) != 2 || len(groups[0].Apartments) != 2 || len(groups[1].Apartments) != 1 {
		t.Fatalf("groups = %+v", groups)
	}
	if !groups[0].Apartments[0].HasTwinWithTenant {
		t.Errorf("a1 shares its address with an assigned apartment: %+v", groups[0].Apartments[0])
	}
	if groups[0].Apartments[1].HasTwinWithTenant || groups[1].Apartments[0].HasTwinWithTenant {
		t.Errorf("no twin expected: %+v", groups)
	}
	if groups[0].HoaID != "h1" || groups[0].Apartments[0].HomeownersAssociation.Name != "One" {
		t.Errorf("group = %+v", groups[0])
	}
	if got := BuildUnassignedGroups(nil, nil); len(got) != 0 {
		t.Errorf("empty = %+v", got)
	}
}
