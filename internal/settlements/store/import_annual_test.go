package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func TestSaveAnnualInsertUpdateAndMissing(t *testing.T) {
	t.Parallel()
	s, _ := seedImport(t)
	ctx := context.Background()
	annualPeriod := settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}

	err := s.SaveFile(ctx, store.FileRecords{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{checkedAnnual()}}, importNow)
	require.NoError(t, err)
	content, err := s.StoredAnnualContent(ctx, "apartment-1", annualPeriod)
	require.NoError(t, err, "annual = %+v err = %v", content, err)
	require.NotNil(t, content, "annual = %+v err = %v", content, err)
	require.Equal(t, 1, len(content.Items), "annual = %+v err = %v", content, err)
	before := settlements.CanonicalAnnualContent(*content)

	changed := checkedAnnual()
	changed.Status = settlements.StatusChanged
	changed.Annual.TotalAmount = decimal.NewFromInt(999)
	err = s.SaveFile(ctx, store.FileRecords{FileName: "roczne2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow)
	require.NoError(t, err)
	content, err = s.StoredAnnualContent(ctx, "apartment-1", annualPeriod)
	require.NoError(t, err, "annual after update = %+v err = %v", content, err)
	require.NotNil(t, content, "annual after update = %+v err = %v", content, err)
	assert.NotEqual(t, before, settlements.CanonicalAnnualContent(*content), "changed annual total was not stored")

	// A changed record for a period that was never stored fails the file.
	missing := checkedAnnual()
	missing.Status = settlements.StatusChanged
	missing.Annual.PeriodFrom = "2026-01-01"
	missing.Annual.PeriodTo = "2026-12-31"
	err = s.SaveFile(ctx, store.FileRecords{FileName: "roczne3.pdf", Records: []settlements.CheckedRecord{missing}}, importNow)
	assert.NotNil(t, err, "changed annual without a stored row must fail")
}

func TestMeterHistoryAndOverlapsWithReplacedScopes(t *testing.T) {
	t.Parallel()
	s, _ := seedImport(t)
	ctx := context.Background()
	rec := checkedUtility(settlements.StatusNew)
	err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{rec}}, importNow)
	require.NoError(t, err)
	err = s.SaveFile(ctx, store.FileRecords{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{checkedAnnual()}}, importNow)
	require.NoError(t, err)
	apt := st.FixtureApartment()
	later := settlements.StoredPeriod{PeriodFrom: "2022-10-01", PeriodTo: "2022-12-31"}

	// The stored reading of the earlier period is history for a later one:
	// same serial, a later reading window than the stored one.
	laterReadings := []settlements.MeterRow{{
		SerialNumber: rec.Utility.Readings[0].SerialNumber,
		StartDate:    rec.Utility.Readings[0].EndDate, EndDate: "2022-10-31",
	}}
	history, err := s.MeterHistory(ctx, laterReadings, apt, later, nil)
	require.NoError(t, err, "history = %+v err = %v, want the stored reading", history, err)
	require.Equal(t, 1, len(history), "history = %+v err = %v, want the stored reading", history, err)
	assert.Equal(t, rec.Utility.Readings[0].SerialNumber, history[0].SerialNumber, "history serial = %+v", history[0])

	// A utility scope that replaces the earlier period hides its readings;
	// an annual scope or another HOA's scope does not.
	replaced := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	history, err = s.MeterHistory(ctx, laterReadings, apt, later, replaced)
	assert.NoError(t, err, "replaced history = %+v err = %v, want none", history, err)
	assert.Equal(t, 0, len(history), "replaced history = %+v err = %v, want none", history, err)
	annualScope := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	history, err = s.MeterHistory(ctx, laterReadings, apt, later, annualScope)
	assert.NoError(t, err, "annual-scoped history = %+v err = %v, want the reading kept", history, err)
	assert.Equal(t, 1, len(history), "annual-scoped history = %+v err = %v, want the reading kept", history, err)

	// Annual overlaps: found plainly, hidden by a matching replaced scope,
	// kept when the scope belongs to another HOA or type.
	overlap := settlements.StoredPeriod{PeriodFrom: "2025-06-01", PeriodTo: "2026-05-31"}
	rows, err := s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, nil)
	require.NoError(t, err, "annual overlap = %+v err = %v", rows, err)
	require.Equal(t, 1, len(rows), "annual overlap = %+v err = %v", rows, err)
	rows, err = s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, []settlements.ReplacedPeriods{{
		Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}},
	}})
	assert.NoError(t, err, "replaced annual overlap = %+v err = %v, want none", rows, err)
	assert.Equal(t, 0, len(rows), "replaced annual overlap = %+v err = %v, want none", rows, err)
	rows, err = s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, []settlements.ReplacedPeriods{
		{Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-other",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
		{Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
	})
	assert.NoError(t, err, "foreign scopes overlap = %+v err = %v, want the annual kept", rows, err)
	assert.Equal(t, 1, len(rows), "foreign scopes overlap = %+v err = %v, want the annual kept", rows, err)

	// CountReplaced only counts the scopes' own type and HOA.
	count, err := s.CountReplaced(ctx, []settlements.ReplacedPeriods{
		{Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
		{Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-other",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}}},
	})
	assert.NoError(t, err, "count replaced = %d err = %v, want 1", count, err)
	assert.Equal(t, 1, count, "count replaced = %d err = %v, want 1", count, err)
}

func TestSaveUtilityChangedWithoutStoredRowFails(t *testing.T) {
	t.Parallel()
	s, _ := seedImport(t)
	ctx := context.Background()
	changed := checkedUtility(settlements.StatusChanged)
	changed.Utility.PeriodFrom = "2023-01-01"
	changed.Utility.PeriodTo = "2023-06-30"
	err := s.SaveFile(ctx, store.FileRecords{FileName: "media2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow)
	assert.NotNil(t, err, "a changed utility record without a stored row must fail the file")
}

func TestSaveUtilityWithGhostApartmentFails(t *testing.T) {
	t.Parallel()
	s, _ := seedImport(t)
	ctx := context.Background()
	ghost := checkedUtility(settlements.StatusNew)
	ghost.Apartment = &settlements.ApartmentCandidate{ID: "ghost-apt", ExternalApartmentID: "ghost-ext"}
	err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{ghost}}, importNow)
	assert.NotNil(t, err, "saving for a missing apartment must fail on the foreign key")
}

func TestTenantMeterReadingsWithoutCodesOrLabel(t *testing.T) {
	t.Parallel()
	s, exec := seedImport(t)
	ctx := context.Background()
	err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}, importNow)
	require.NoError(t, err)
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'u1@example.com', now()) ON CONFLICT (id) DO NOTHING`)
	exec(`UPDATE "Apartment" SET "userId" = 'u1' WHERE id = 'apartment-1'`)
	// A second settlement with no summaries: its meter has no codes.
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('u2', 'apartment-1', '2023-01-01', '2023-06-30', '2023-07-10', 'Jan', 'media2.pdf', 1, now())`)
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('m-extra', 1, 'u2', 'XX 99', 'sx', '', 'm3', '2023-01-01', 0, '2023-06-30', 3, 3)`)

	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	readings, err := s.ListMeterReadings(ctx, "u1", "apartment-1", from, settlements.ReadingsQuery{})
	require.NoError(t, err)
	foundCodeless := false
	for _, reading := range readings {
		if reading.Reading.Device == "XX 99" {
			foundCodeless = len(reading.Codes) == 0
		}
	}
	assert.True(t, foundCodeless, "readings = %+v, want the XX 99 meter with empty codes", readings)
	options, err := s.ListMeterOptions(ctx, "u1", "apartment-1", from)
	require.NoError(t, err)
	foundLabel := false
	for _, option := range options {
		if option.Device == "XX 99" && option.Label == "XX 99" {
			foundLabel = true
		}
	}
	assert.True(t, foundLabel, "options = %+v, want XX 99 with the device as label", options)
	// A meter filter narrows the readings.
	filtered, err := s.ListMeterReadings(ctx, "u1", "apartment-1", from, settlements.ReadingsQuery{Meter: settlements.StringPtr("XX 99")})
	assert.NoError(t, err, "filtered = %+v err=%v", filtered, err)
	assert.Equal(t, 1, len(filtered), "filtered = %+v err=%v", filtered, err)
}
