package store

import (
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
)

func TestApplySlashBuilding(t *testing.T) {
	var params ListAdminApartmentsParams
	applySlashBuilding(&params, apartments.Match{
		{Field: apartments.FieldAddress, Text: "Lipowa"},
		{Field: apartments.FieldBuilding, Text: "5"},
	})
	if !params.HasSlashAddr || params.PSlashAddress == nil || params.PSlashBuilding2 == nil {
		t.Errorf("slash address params = %+v", params)
	}

	params = ListAdminApartmentsParams{}
	applySlashBuilding(&params, apartments.Match{
		{Field: apartments.FieldBuilding, Text: "7"},
		{Field: apartments.FieldCity, Text: "Gdańsk"},
		{Field: apartments.FieldOwner, Text: "Jan"},
	})
	if params.HasSlashAddr || !params.HasSlashBuilding || params.PSlashBuilding == nil {
		t.Errorf("building params = %+v", params)
	}

	params = ListAdminApartmentsParams{}
	applySlashBuilding(&params, apartments.Match{{Field: apartments.FieldCity, Text: "Gdańsk"}})
	if params.HasSlashBuilding || params.HasSlashAddr {
		t.Errorf("city-only params = %+v", params)
	}
	applySlashBuilding(&params, nil)
}

func TestApplyPlainBranches(t *testing.T) {
	var params ListAdminApartmentsParams
	applyPlain(&params, apartments.Match{
		{Field: apartments.FieldAddress, Text: "Lipowa"},
		{Field: apartments.FieldBuilding, Text: "5"},
	})
	if !params.HasAddrBuilding || params.PAddr2 == nil || params.PBuilding2 == nil {
		t.Errorf("pair params = %+v", params)
	}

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
	if params.PNumber != "%7%" {
		t.Errorf("number = %q", params.PNumber)
	}
	if params.POwner == nil || params.PEmail == nil || params.PAddress == nil || params.PBuilding == nil || params.PCity == nil {
		t.Errorf("text params missing: %+v", params)
	}
	if params.PExtOwner != "%OWN1%" || params.PExtApt != "%APT1%" {
		t.Errorf("external params = %v %v", params.PExtOwner, params.PExtApt)
	}
}
