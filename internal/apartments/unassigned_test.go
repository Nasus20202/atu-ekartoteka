package apartments

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func strPtr(s string) *string { return &s }

func TestBuildUnassignedGroups(t *testing.T) {
	t.Parallel()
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
	require.Len(t, groups, 2, "groups = %+v", groups)
	require.Len(t, groups[0].Apartments, 2, "groups = %+v", groups)
	require.Len(t, groups[1].Apartments, 1, "groups = %+v", groups)
	assert.True(t, groups[0].Apartments[0].HasTwinWithTenant, "a1 shares its address with an assigned apartment: %+v", groups[0].Apartments[0])
	assert.False(t, groups[0].Apartments[1].HasTwinWithTenant, "no twin expected: %+v", groups)
	assert.False(t, groups[1].Apartments[0].HasTwinWithTenant, "no twin expected: %+v", groups)
	assert.Equal(t, "h1", groups[0].HoaID, "group = %+v", groups[0])
	assert.Equal(t, "One", groups[0].Apartments[0].HomeownersAssociation.Name, "group = %+v", groups[0])
	got := BuildUnassignedGroups(nil, nil)
	assert.Empty(t, got, "empty = %+v", got)
}
