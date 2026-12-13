package store

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
)

func TestApplySlashBuilding(t *testing.T) {
	t.Parallel()
	var params ListAdminApartmentsParams
	applySlashBuilding(&params, apartments.Match{
		{Field: apartments.FieldAddress, Text: "Lipowa"},
		{Field: apartments.FieldBuilding, Text: "5"},
	})
	assert.True(t, params.HasSlashAddr, "slash address params = %+v", params)
	assert.NotNil(t, params.PSlashAddress, "slash address params = %+v", params)
	assert.NotNil(t, params.PSlashBuilding2, "slash address params = %+v", params)

	params = ListAdminApartmentsParams{}
	applySlashBuilding(&params, apartments.Match{
		{Field: apartments.FieldBuilding, Text: "7"},
		{Field: apartments.FieldCity, Text: "Gdańsk"},
		{Field: apartments.FieldOwner, Text: "Jan"},
	})
	assert.False(t, params.HasSlashAddr, "building params = %+v", params)
	assert.True(t, params.HasSlashBuilding, "building params = %+v", params)
	assert.NotNil(t, params.PSlashBuilding, "building params = %+v", params)

	params = ListAdminApartmentsParams{}
	applySlashBuilding(&params, apartments.Match{{Field: apartments.FieldCity, Text: "Gdańsk"}})
	assert.False(t, params.HasSlashBuilding, "city-only params = %+v", params)
	assert.False(t, params.HasSlashAddr, "city-only params = %+v", params)
	applySlashBuilding(&params, nil)
}

func TestApplyPlainBranches(t *testing.T) {
	t.Parallel()
	var params ListAdminApartmentsParams
	applyPlain(&params, apartments.Match{
		{Field: apartments.FieldAddress, Text: "Lipowa"},
		{Field: apartments.FieldBuilding, Text: "5"},
	})
	assert.True(t, params.HasAddrBuilding, "pair params = %+v", params)
	assert.NotNil(t, params.PAddr2, "pair params = %+v", params)
	assert.NotNil(t, params.PBuilding2, "pair params = %+v", params)

	params = ListAdminApartmentsParams{}
	applyPlain(&params, apartments.Match{
		{Field: apartments.FieldNumber, Text: "7"},
		{Field: apartments.FieldOwner, Text: "Jan"},
		{Field: apartments.FieldEmail, Text: "jan@example.com"},
		{Field: apartments.FieldAddress, Text: "Lipowa"},
		{Field: apartments.FieldBuilding, Text: "5"},
		{Field: apartments.FieldCity, Text: "Gdańsk"},
		{Field: apartments.FieldExternalOwnerID, Text: "OWN1"},
		{Field: apartments.FieldExternalApartmentID, Text: "APT1"},
	})
	assert.Equal(t, "%7%", params.PNumber, "number = %q", params.PNumber)
	assert.NotNil(t, params.POwner, "text params missing: %+v", params)
	assert.NotNil(t, params.PEmail, "text params missing: %+v", params)
	assert.NotNil(t, params.PAddress, "text params missing: %+v", params)
	assert.NotNil(t, params.PBuilding, "text params missing: %+v", params)
	assert.NotNil(t, params.PCity, "text params missing: %+v", params)
	assert.Equal(t, "%OWN1%", params.PExtOwner, "external params = %v %v", params.PExtOwner, params.PExtApt)
	assert.Equal(t, "%APT1%", params.PExtApt, "external params = %v %v", params.PExtOwner, params.PExtApt)
}
