package store_test

import (
	"context"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func TestAdminSettlements(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt")
		VALUES ('adm-hoa-1', 'adm-ext-1', 'Admin HOA', now())
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('adm-apt-1', '1', 'adm-hoa-1', 'adm-apt-1', 'adm-own-1', now())
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('adm-u-old', 'adm-apt-1', '2020-01-01', '2020-06-30', '2020-07-10', 'Jan', 'old.pdf', 1, now()),
		       ('adm-u-1', 'adm-apt-1', '2025-01-01', '2025-06-30', '2025-07-10', 'Jan', 'media.pdf', 5, now())
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "UtilitySettlementSummary" (id, "lineNo", "settlementId", code, consumption, "advanceQuantity", difference, amount)
		VALUES ('adm-s-1', 1, 'adm-u-1', 'CW', 10, 10, 0, 50)
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('adm-m-1', 1, 'adm-u-1', 'CW 01', 's1', 'CW', 'm3', '2025-01-01', 100, '2025-06-30', 110, 10)
		ON CONFLICT (id) DO NOTHING`)
	exec(`INSERT INTO "AnnualCostSettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('adm-a-1', 'adm-apt-1', '2025-01-01', '2025-12-31', '2026-01-10', 'Jan', 'costs.pdf', 3, now())
		ON CONFLICT (id) DO NOTHING`)

	s := store.NewSettlements(db)
	periods, err := s.ListAdminUtilityPeriods(ctx, "adm-apt-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(periods) != 2 || periods[0].ID != "adm-u-1" {
		t.Fatalf("periods = %+v, want newest first without a window", periods)
	}
	found, err := s.FindAdminUtilitySettlement(ctx, "adm-apt-1", "adm-u-1")
	if err != nil || found == nil || len(found.Readings) != 1 {
		t.Fatalf("utility = %+v err = %v", found, err)
	}
	foreign, err := s.FindAdminUtilitySettlement(ctx, "adm-apt-1", "adm-u-old")
	if err != nil || foreign == nil {
		t.Errorf("old period must be found without a window: %+v err = %v", foreign, err)
	}
	missing, err := s.FindAdminUtilitySettlement(ctx, "other-apt", "adm-u-1")
	if err != nil || missing != nil {
		t.Errorf("other apartment = %+v err = %v, want nil, nil", missing, err)
	}
	annual, err := s.FindAdminAnnualSettlement(ctx, "adm-apt-1", "adm-a-1")
	if err != nil || annual == nil {
		t.Errorf("annual = %+v err = %v", annual, err)
	}
	readings, err := s.ListAdminMeterReadings(ctx, "adm-apt-1", settlements.ReadingsQuery{})
	if err != nil || len(readings) != 1 || len(readings[0].Codes) != 1 || readings[0].Codes[0] != "CW" {
		t.Errorf("readings = %+v err = %v", readings, err)
	}
	options, err := s.ListAdminMeterOptions(ctx, "adm-apt-1")
	if err != nil || len(options) != 1 || options[0].Device != "CW 01" {
		t.Errorf("options = %+v err = %v", options, err)
	}
	annualPeriods, err := s.ListAdminAnnualPeriods(ctx, "adm-apt-1")
	if err != nil || len(annualPeriods) != 1 {
		t.Errorf("annual periods = %+v err = %v", annualPeriods, err)
	}
}

func TestAdminMeterReadingsWithoutCodesOrLabel(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('hoa-x', 'hoa-x', 'HOA X', now())`)
	exec(`INSERT INTO "Apartment" (id, number, "homeownersAssociationId", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('apt-x', '9', 'hoa-x', 'apt-x', 'own-x', now())`)
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('u-x', 'apt-x', '2025-01-01', '2025-06-30', '2025-07-10', 'Jan', 'media.pdf', 5, now())`)
	// A meter outside every summary code, with an empty label.
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('m-x', 1, 'u-x', 'XX 99', 'sx', '', 'm3', '2025-01-01', 0, '2025-06-30', 3, 3)`)

	s := store.NewSettlements(db)
	readings, err := s.ListAdminMeterReadings(ctx, "apt-x", settlements.ReadingsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 1 || readings[0].Reading.Device != "XX 99" || len(readings[0].Codes) != 0 {
		t.Fatalf("readings = %+v, want the codeless meter with empty codes", readings)
	}
	options, err := s.ListAdminMeterOptions(ctx, "apt-x")
	if err != nil {
		t.Fatal(err)
	}
	if len(options) != 1 || options[0].Label != "XX 99" {
		t.Errorf("options = %+v, want the device as the label fallback", options)
	}
}
