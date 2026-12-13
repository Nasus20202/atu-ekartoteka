package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"

	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

var from = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func TestTenantSettlements(t *testing.T) {
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err)
	require.Equal(t, 3, len(options), "options = %+v, want Adama first, then Lipowa by number", options)
	require.Equal(t, "a0", options[0].ID, "options = %+v, want Adama first, then Lipowa by number", options)
	require.Equal(t, "a1", options[1].ID, "options = %+v, want Adama first, then Lipowa by number", options)
	require.Equal(t, "a2", options[2].ID, "options = %+v, want Adama first, then Lipowa by number", options)
	assert.Equal(t, "HOA One", options[1].HoaName, "option = %+v", options[1])
	assert.NotNil(t, options[1].Address, "option = %+v", options[1])
	assert.Equal(t, "Lipowa", *options[1].Address, "option = %+v", options[1])

	periods, err := s.ListUtilityPeriods(ctx, "u", "a1", from)
	require.NoError(t, err)
	require.Equal(t, 2, len(periods), "utility periods = %+v, want u2, u1 in the window", periods)
	require.Equal(t, "u2", periods[0].ID, "utility periods = %+v, want u2, u1 in the window", periods)
	require.Equal(t, "u1", periods[1].ID, "utility periods = %+v, want u2, u1 in the window", periods)
	foreignPeriods, err := s.ListUtilityPeriods(ctx, "u", "foreign", from)
	assert.NoError(t, err, "foreign periods = %+v err = %v, want none", foreignPeriods, err)
	assert.Equal(t, 0, len(foreignPeriods), "foreign periods = %+v err = %v, want none", foreignPeriods, err)
	annualPeriods, err := s.ListAnnualPeriods(ctx, "u", "a1", from)
	require.NoError(t, err, "annual periods = %+v err = %v", annualPeriods, err)
	require.Equal(t, 1, len(annualPeriods), "annual periods = %+v err = %v", annualPeriods, err)
	require.Equal(t, "r1", annualPeriods[0].ID, "annual periods = %+v err = %v", annualPeriods, err)

	row, err := s.FindUtilitySettlement(ctx, "u", "a1", "u1", from)
	require.NoError(t, err, "utility = %+v err = %v", row, err)
	require.NotNil(t, row, "utility = %+v err = %v", row, err)
	assert.Equal(t, "100.5", row.Settlement.TotalAmount.String(), "settlement = %+v", row.Settlement)
	assert.Equal(t, "Jan Kowalski", row.Settlement.PrintedOwner, "settlement = %+v", row.Settlement)
	assert.Equal(t, 2, len(row.Lines), "lines = %+v, want lineNo order", row.Lines)
	assert.Equal(t, "l1", row.Lines[0].ID, "lines = %+v, want lineNo order", row.Lines)
	assert.Equal(t, "l2", row.Lines[1].ID, "lines = %+v, want lineNo order", row.Lines)
	assert.Equal(t, 3, len(row.Readings), "readings = %+v, want lineNo order", row.Readings)
	assert.Equal(t, "m1", row.Readings[0].ID, "readings = %+v, want lineNo order", row.Readings)
	assert.Equal(t, 2, len(row.CodeSums), "code sums = %+v, want ZW then CW summed", row.CodeSums)
	assert.Equal(t, "ZW", row.CodeSums[0].Code, "code sums = %+v, want ZW then CW summed", row.CodeSums)
	assert.Equal(t, "CW", row.CodeSums[1].Code, "code sums = %+v, want ZW then CW summed", row.CodeSums)
	assert.Equal(t, "12", row.CodeSums[1].Consumption.String(), "code sums = %+v, want ZW then CW summed", row.CodeSums)
	assert.Equal(t, "60", row.CodeSums[1].Amount.String(), "code sums = %+v, want ZW then CW summed", row.CodeSums)
	assert.Equal(t, "50", row.KindSums.AdvanceAmount.String(), "kind sums = %+v", row.KindSums)
	assert.Equal(t, "7", row.KindSums.ConsumptionAmount.String(), "kind sums = %+v", row.KindSums)
	dto := settlements.ToUtilityDTO(row.Settlement, row.Lines, row.Readings, row.CodeSums, row.KindSums)
	assert.Equal(t, 2, len(dto.Utilities), "dto utilities = %+v", dto.Utilities)
	assert.Equal(t, "ZW", dto.Utilities[0].Code, "dto utilities = %+v", dto.Utilities)
	assert.Equal(t, "CW", dto.Utilities[1].Code, "dto utilities = %+v", dto.Utilities)
	assert.Equal(t, 2, len(dto.Utilities[1].Lines), "dto utilities = %+v", dto.Utilities)
	assert.Equal(t, 2, len(dto.Utilities[1].Meters), "dto utilities = %+v", dto.Utilities)

	outside, err := s.FindUtilitySettlement(ctx, "u", "a1", "u-old", from)
	assert.NoError(t, err, "out of window = %+v err = %v, want nil", outside, err)
	assert.Nil(t, outside, "out of window = %+v err = %v, want nil", outside, err)
	foreign, err := s.FindUtilitySettlement(ctx, "u", "a1", "u-foreign", from)
	assert.NoError(t, err, "foreign settlement = %+v err = %v, want nil", foreign, err)
	assert.Nil(t, foreign, "foreign settlement = %+v err = %v, want nil", foreign, err)

	annualRow, err := s.FindAnnualSettlement(ctx, "u", "a1", "r1", from)
	assert.NoError(t, err, "annual = %+v err = %v, want items in lineNo order", annualRow, err)
	assert.NotNil(t, annualRow, "annual = %+v err = %v, want items in lineNo order", annualRow, err)
	assert.Equal(t, 2, len(annualRow.Items), "annual = %+v err = %v, want items in lineNo order", annualRow, err)
	assert.Equal(t, "i1", annualRow.Items[0].ID, "annual = %+v err = %v, want items in lineNo order", annualRow, err)
	assert.Equal(t, "i2", annualRow.Items[1].ID, "annual = %+v err = %v, want items in lineNo order", annualRow, err)

	// Readings: default endDate desc, then device asc tie-break (m1 before m3).
	readings, err := s.ListMeterReadings(ctx, "u", "a1", from, settlements.AllReadings)
	require.NoError(t, err)
	require.Equal(t, 3, len(readings), "readings = %+v, want m1, m3, m2", readings)
	require.Equal(t, "m1", readings[0].Reading.ID, "readings = %+v, want m1, m3, m2", readings)
	require.Equal(t, "m3", readings[1].Reading.ID, "readings = %+v, want m1, m3, m2", readings)
	require.Equal(t, "m2", readings[2].Reading.ID, "readings = %+v, want m1, m3, m2", readings)
	assert.Equal(t, 3, len(readings[0].Codes), "codes = %+v, want summary codes in lineNo order", readings[0].Codes)
	assert.Equal(t, "ZW", readings[0].Codes[0], "codes = %+v, want summary codes in lineNo order", readings[0].Codes)

	meter := "CW 01"
	asc := settlements.ToReadingsQuery(&meter, strp("consumption"), strp("asc"))
	filtered, err := s.ListMeterReadings(ctx, "u", "a1", from, asc)
	assert.NoError(t, err, "filtered = %+v err = %v, want m2, m1 by consumption asc", filtered, err)
	assert.Equal(t, 2, len(filtered), "filtered = %+v err = %v, want m2, m1 by consumption asc", filtered, err)
	assert.Equal(t, "m2", filtered[0].Reading.ID, "filtered = %+v err = %v, want m2, m1 by consumption asc", filtered, err)
	assert.Equal(t, "m1", filtered[1].Reading.ID, "filtered = %+v err = %v, want m2, m1 by consumption asc", filtered, err)

	meters, err := s.ListMeterOptions(ctx, "u", "a1", from)
	require.NoError(t, err)
	assert.Equal(t, 2, len(meters), "meters = %+v, want CW 01 with max label then ZW 01", meters)
	assert.Equal(t, "CW 01", meters[0].Device, "meters = %+v, want CW 01 with max label then ZW 01", meters)
	assert.Equal(t, "CW 01 B", meters[0].Label, "meters = %+v, want CW 01 with max label then ZW 01", meters)
	assert.Equal(t, "ZW 01", meters[1].Device, "meters = %+v, want CW 01 with max label then ZW 01", meters)
}

func strp(v string) *string { return &v }
