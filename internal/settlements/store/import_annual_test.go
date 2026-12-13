package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func TestSaveAnnualInsertUpdateAndMissing(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	annualPeriod := settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}

	if err := s.SaveFile(ctx, store.FileRecords{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{checkedAnnual()}}, importNow); err != nil {
		t.Fatal(err)
	}
	content, err := s.StoredAnnualContent(ctx, "apartment-1", annualPeriod)
	if err != nil || content == nil || len(content.Items) != 1 {
		t.Fatalf("annual = %+v err = %v", content, err)
	}
	before := settlements.CanonicalAnnualContent(*content)

	changed := checkedAnnual()
	changed.Status = settlements.StatusChanged
	changed.Annual.TotalAmount = decimal.NewFromInt(999)
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "roczne2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow); err != nil {
		t.Fatal(err)
	}
	content, err = s.StoredAnnualContent(ctx, "apartment-1", annualPeriod)
	if err != nil || content == nil {
		t.Fatalf("annual after update = %+v err = %v", content, err)
	}
	if settlements.CanonicalAnnualContent(*content) == before {
		t.Error("changed annual total was not stored")
	}

	// A changed record for a period that was never stored fails the file.
	missing := checkedAnnual()
	missing.Status = settlements.StatusChanged
	missing.Annual.PeriodFrom = "2026-01-01"
	missing.Annual.PeriodTo = "2026-12-31"
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "roczne3.pdf", Records: []settlements.CheckedRecord{missing}}, importNow); err == nil {
		t.Error("changed annual without a stored row must fail")
	}
}

func TestMeterHistoryAndOverlapsWithReplacedScopes(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	rec := checkedUtility(settlements.StatusNew)
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{rec}}, importNow); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{checkedAnnual()}}, importNow); err != nil {
		t.Fatal(err)
	}
	apt := st.FixtureApartment()
	later := settlements.StoredPeriod{PeriodFrom: "2022-10-01", PeriodTo: "2022-12-31"}

	// The stored reading of the earlier period is history for a later one:
	// same serial, a later reading window than the stored one.
	laterReadings := []settlements.MeterRow{{
		SerialNumber: rec.Utility.Readings[0].SerialNumber,
		StartDate:    rec.Utility.Readings[0].EndDate, EndDate: "2022-10-31",
	}}
	history, err := s.MeterHistory(ctx, laterReadings, apt, later, nil)
	if err != nil || len(history) != 1 {
		t.Fatalf("history = %+v err = %v, want the stored reading", history, err)
	}
	if history[0].SerialNumber != rec.Utility.Readings[0].SerialNumber {
		t.Errorf("history serial = %+v", history[0])
	}

	// A utility scope that replaces the earlier period hides its readings;
	// an annual scope or another HOA's scope does not.
	replaced := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	history, err = s.MeterHistory(ctx, laterReadings, apt, later, replaced)
	if err != nil || len(history) != 0 {
		t.Errorf("replaced history = %+v err = %v, want none", history, err)
	}
	annualScope := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	history, err = s.MeterHistory(ctx, laterReadings, apt, later, annualScope)
	if err != nil || len(history) != 1 {
		t.Errorf("annual-scoped history = %+v err = %v, want the reading kept", history, err)
	}

	// Annual overlaps: found plainly, hidden by a matching replaced scope,
	// kept when the scope belongs to another HOA or type.
	overlap := settlements.StoredPeriod{PeriodFrom: "2025-06-01", PeriodTo: "2026-05-31"}
	rows, err := s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, nil)
	if err != nil || len(rows) != 1 {
		t.Fatalf("annual overlap = %+v err = %v", rows, err)
	}
	rows, err = s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, []settlements.ReplacedPeriods{{
		Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}},
	}})
	if err != nil || len(rows) != 0 {
		t.Errorf("replaced annual overlap = %+v err = %v, want none", rows, err)
	}
	rows, err = s.OverlappingPeriods(ctx, settlements.DocumentAnnual, apt, overlap, []settlements.ReplacedPeriods{
		{Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-other",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
		{Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
	})
	if err != nil || len(rows) != 1 {
		t.Errorf("foreign scopes overlap = %+v err = %v, want the annual kept", rows, err)
	}

	// CountReplaced only counts the scopes' own type and HOA.
	count, err := s.CountReplaced(ctx, []settlements.ReplacedPeriods{
		{Type: settlements.DocumentAnnual, HomeownersAssociationID: "hoa-1",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"}}},
		{Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-other",
			Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}}},
	})
	if err != nil || count != 1 {
		t.Errorf("count replaced = %d err = %v, want 1", count, err)
	}
}

func TestSaveUtilityChangedWithoutStoredRowFails(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	changed := checkedUtility(settlements.StatusChanged)
	changed.Utility.PeriodFrom = "2023-01-01"
	changed.Utility.PeriodTo = "2023-06-30"
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "media2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow); err == nil {
		t.Error("a changed utility record without a stored row must fail the file")
	}
}

func TestSaveUtilityWithGhostApartmentFails(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	ghost := checkedUtility(settlements.StatusNew)
	ghost.Apartment = &settlements.ApartmentCandidate{ID: "ghost-apt", ExternalApartmentID: "ghost-ext"}
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{ghost}}, importNow); err == nil {
		t.Error("saving for a missing apartment must fail on the foreign key")
	}
}

func TestTenantMeterReadingsWithoutCodesOrLabel(t *testing.T) {
	s, exec := seedImport(t)
	ctx := context.Background()
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}, importNow); err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO "User" (id, email, "updatedAt") VALUES ('u1', 'u1@example.com', now()) ON CONFLICT (id) DO NOTHING`)
	exec(`UPDATE "Apartment" SET "userId" = 'u1' WHERE id = 'apartment-1'`)
	// A second settlement with no summaries: its meter has no codes.
	exec(`INSERT INTO "UtilitySettlement" (id, "apartmentId", "periodFrom", "periodTo", "issuedOn", "printedOwner", "sourceFileName", "totalAmount", "updatedAt")
		VALUES ('u2', 'apartment-1', '2023-01-01', '2023-06-30', '2023-07-10', 'Jan', 'media2.pdf', 1, now())`)
	exec(`INSERT INTO "MeterReading" (id, "lineNo", "settlementId", device, "serialNumber", label, unit, "startDate", "startValue", "endDate", "endValue", consumption)
		VALUES ('m-extra', 1, 'u2', 'XX 99', 'sx', '', 'm3', '2023-01-01', 0, '2023-06-30', 3, 3)`)

	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	readings, err := s.ListMeterReadings(ctx, "u1", "apartment-1", from, settlements.ReadingsQuery{})
	if err != nil {
		t.Fatal(err)
	}
	foundCodeless := false
	for _, reading := range readings {
		if reading.Reading.Device == "XX 99" {
			foundCodeless = len(reading.Codes) == 0
		}
	}
	if !foundCodeless {
		t.Errorf("readings = %+v, want the XX 99 meter with empty codes", readings)
	}
	options, err := s.ListMeterOptions(ctx, "u1", "apartment-1", from)
	if err != nil {
		t.Fatal(err)
	}
	foundLabel := false
	for _, option := range options {
		if option.Device == "XX 99" && option.Label == "XX 99" {
			foundLabel = true
		}
	}
	if !foundLabel {
		t.Errorf("options = %+v, want XX 99 with the device as label", options)
	}
	// A meter filter narrows the readings.
	filtered, err := s.ListMeterReadings(ctx, "u1", "apartment-1", from, settlements.ReadingsQuery{Meter: settlements.StringPtr("XX 99")})
	if err != nil || len(filtered) != 1 {
		t.Errorf("filtered = %+v err=%v", filtered, err)
	}
}
