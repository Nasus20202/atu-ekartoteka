package store_test

import (
	"context"
	"testing"
	"time"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var from = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func TestTenantSettlements(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u', 'u@example.com', now()), ('other', 'o@example.com', now())`)
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, header, footer, "updatedAt")
		VALUES ('h1', 'h1', 'HOA One', 'Head', 'Foot', now())`)
	apartment := `INSERT INTO "Apartment" (id, number, address, building, owner, "homeownersAssociationId", "userId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ($1, $2, $4, 'A', 'Jan Kowalski', 'h1', $3, true, $1, $1, now())`
	exec(apartment, "a2", "10", "u", "Lipowa")
	exec(apartment, "a1", "2", "u", "Lipowa")
	exec(apartment, "a0", "1", "u", "Adama")
	exec(apartment, "foreign", "1", "other", "Adama")

	utility := `INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ($1, 'a1', $2, $3, '2025-07-10', 'Jan Kowalski', 'media.pdf', 100.5, now())`
	exec(utility, "u-old", "2023-01-01", "2023-06-30")
	exec(utility, "u1", "2025-01-01", "2025-06-30")
	exec(utility, "u2", "2025-07-01", "2025-12-31")
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('u-foreign', 'foreign', '2025-01-01', '2025-06-30', '2025-07-10', 'Inny', 'media.pdf', 1, now())`)

	summary := `INSERT INTO "UtilitySettlementSummary" (id, "lineNo", "settlementId", code, consumption, "advanceQuantity", difference, amount)
		VALUES ($1, $2, 'u1', $3, $4, $5, 0, $6)`
	// ZW is listed before CW on the printout, so its sums come first.
	exec(summary, "s2", 2, "CW", 10, 10, 50)
	exec(summary, "s1", 1, "ZW", 5, 5, 25)
	exec(summary, "s3", 3, "CW", 2, 2, 10)

	line := `INSERT INTO "UtilitySettlementLine" (id, "lineNo", "settlementId", kind, description, "dateFrom", "dateTo", quantity, "unitPrice", amount)
		VALUES ($1, $2, 'u1', $3, $4, '2025-01-01', '2025-06-30', 1, 2, $5)`
	exec(line, "l2", 2, "CONSUMPTION", "Rozliczenie CW", 7)
	exec(line, "l1", 1, "ADVANCE", "Zaliczka CW", 50)

	reading := `INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ($1, $2, 'u1', $3, $4, $5, 'm3', '2025-01-01', $6, $7, $8, $9)`
	exec(reading, "m1", 1, "CW 01", "s1", "CW 01 A", 100, "2025-06-30", 110, 10)
	exec(reading, "m2", 2, "CW 01", "s1", "CW 01 B", 90, "2025-03-31", 95, 5)
	exec(reading, "m3", 3, "ZW 01", "s2", "ZW 01", 0, "2025-06-30", 3, 3)
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('m-old', 1, 'u-old', 'CW 01', 's1', 'CW 01 old', 'm3', '2023-01-01', 1, '2023-06-30', 2, 1)`)

	annual := `INSERT INTO "AnnualCostSettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('r1', 'a1', '2025-01-01', '2025-12-31', '2026-01-10', 'Jan Kowalski', 'roczne.pdf', 200, now())`
	exec(annual)
	exec(`INSERT INTO "AnnualCostSettlementItem" (id, "lineNo", "settlementId", title, "basisDescription", "periodFrom", "periodTo", "communityAmount", "flatBasis", "communityBasis", coefficient, amount)
		VALUES ('i2', 2, 'r1', 'DRUGA', 'Druga', '2025-01-01', '2025-12-31', 2, 2, 2, 0.2, 2),
		       ('i1', 1, 'r1', 'PIERWSZA', 'Pierwsza', '2025-01-01', '2025-12-31', 1, 1, 1, 0.1, 1)`)

	s := store.NewSettlements(db)

	// Apartment options are ordered by address, number, id.
	options, err := apartmentsstore.NewApartments(db).ListUserApartmentOptions(ctx, "u")
	if err != nil {
		t.Fatal(err)
	}
	if len(options) != 3 || options[0].ID != "a0" || options[1].ID != "a1" || options[2].ID != "a2" {
		t.Fatalf("options = %+v, want Adama first, then Lipowa by number", options)
	}
	if options[1].HoaName != "HOA One" || options[1].Address == nil || *options[1].Address != "Lipowa" {
		t.Errorf("option = %+v", options[1])
	}

	periods, err := s.ListUtilityPeriods(ctx, "u", "a1", from)
	if err != nil {
		t.Fatal(err)
	}
	if len(periods) != 2 || periods[0].ID != "u2" || periods[1].ID != "u1" {
		t.Fatalf("utility periods = %+v, want u2, u1 in the window", periods)
	}
	foreignPeriods, err := s.ListUtilityPeriods(ctx, "u", "foreign", from)
	if err != nil || len(foreignPeriods) != 0 {
		t.Errorf("foreign periods = %+v err = %v, want none", foreignPeriods, err)
	}
	annualPeriods, err := s.ListAnnualPeriods(ctx, "u", "a1", from)
	if err != nil || len(annualPeriods) != 1 || annualPeriods[0].ID != "r1" {
		t.Fatalf("annual periods = %+v err = %v", annualPeriods, err)
	}

	row, err := s.FindUtilitySettlement(ctx, "u", "a1", "u1", from)
	if err != nil || row == nil {
		t.Fatalf("utility = %+v err = %v", row, err)
	}
	if row.Settlement.TotalAmount.String() != "100.5" || row.Settlement.PrintedOwner != "Jan Kowalski" {
		t.Errorf("settlement = %+v", row.Settlement)
	}
	if len(row.Lines) != 2 || row.Lines[0].ID != "l1" || row.Lines[1].ID != "l2" {
		t.Errorf("lines = %+v, want lineNo order", row.Lines)
	}
	if len(row.Readings) != 3 || row.Readings[0].ID != "m1" {
		t.Errorf("readings = %+v, want lineNo order", row.Readings)
	}
	if len(row.CodeSums) != 2 || row.CodeSums[0].Code != "ZW" || row.CodeSums[1].Code != "CW" ||
		row.CodeSums[1].Consumption.String() != "12" || row.CodeSums[1].Amount.String() != "60" {
		t.Errorf("code sums = %+v, want ZW then CW summed", row.CodeSums)
	}
	if row.KindSums.AdvanceAmount.String() != "50" || row.KindSums.ConsumptionAmount.String() != "7" {
		t.Errorf("kind sums = %+v", row.KindSums)
	}
	dto := settlements.ToUtilityDTO(row.Settlement, row.Lines, row.Readings, row.CodeSums, row.KindSums)
	if len(dto.Utilities) != 2 || dto.Utilities[0].Code != "ZW" || dto.Utilities[1].Code != "CW" ||
		len(dto.Utilities[1].Lines) != 2 || len(dto.Utilities[1].Meters) != 2 {
		t.Errorf("dto utilities = %+v", dto.Utilities)
	}

	outside, err := s.FindUtilitySettlement(ctx, "u", "a1", "u-old", from)
	if err != nil || outside != nil {
		t.Errorf("out of window = %+v err = %v, want nil", outside, err)
	}
	foreign, err := s.FindUtilitySettlement(ctx, "u", "a1", "u-foreign", from)
	if err != nil || foreign != nil {
		t.Errorf("foreign settlement = %+v err = %v, want nil", foreign, err)
	}

	annualRow, err := s.FindAnnualSettlement(ctx, "u", "a1", "r1", from)
	if err != nil || annualRow == nil || len(annualRow.Items) != 2 ||
		annualRow.Items[0].ID != "i1" || annualRow.Items[1].ID != "i2" {
		t.Errorf("annual = %+v err = %v, want items in lineNo order", annualRow, err)
	}

	// Readings: default endDate desc, then device asc tie-break (m1 before m3).
	readings, err := s.ListMeterReadings(ctx, "u", "a1", from, settlements.AllReadings)
	if err != nil {
		t.Fatal(err)
	}
	if len(readings) != 3 || readings[0].Reading.ID != "m1" || readings[1].Reading.ID != "m3" || readings[2].Reading.ID != "m2" {
		t.Fatalf("readings = %+v, want m1, m3, m2", readings)
	}
	if len(readings[0].Codes) != 3 || readings[0].Codes[0] != "ZW" {
		t.Errorf("codes = %+v, want summary codes in lineNo order", readings[0].Codes)
	}

	meter := "CW 01"
	asc := settlements.ToReadingsQuery(&meter, strp("consumption"), strp("asc"))
	filtered, err := s.ListMeterReadings(ctx, "u", "a1", from, asc)
	if err != nil || len(filtered) != 2 || filtered[0].Reading.ID != "m2" || filtered[1].Reading.ID != "m1" {
		t.Errorf("filtered = %+v err = %v, want m2, m1 by consumption asc", filtered, err)
	}

	meters, err := s.ListMeterOptions(ctx, "u", "a1", from)
	if err != nil {
		t.Fatal(err)
	}
	if len(meters) != 2 || meters[0].Device != "CW 01" || meters[0].Label != "CW 01 B" || meters[1].Device != "ZW 01" {
		t.Errorf("meters = %+v, want CW 01 with max label then ZW 01", meters)
	}
}

func strp(v string) *string { return &v }
