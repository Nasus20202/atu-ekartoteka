package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

var importNow = time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)

func seedImport(t *testing.T) (*store.Settlements, func(string, ...any)) {
	t.Helper()
	db := dbtest.New(t).DB
	ctx := context.Background()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := db.Writer().Exec(ctx, sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO "HomeownersAssociation" (id, "externalId", name, "updatedAt") VALUES ('hoa-1', 'hoa-1', 'HOA One', now())`)
	exec(`INSERT INTO "Apartment" (id, number, address, building, owner, "homeownersAssociationId", "isActive", "externalApartmentId", "externalOwnerId", "updatedAt")
		VALUES ('apartment-1', '1', 'ul. Lipowa', '5', 'Kowalska Anna', 'hoa-1', true, 'TST01-TST01-00000-00001M', 'own-1', now())`)
	charge := `INSERT INTO "Charge" (id, "externalLineNo", "apartmentId", "dateFrom", "dateTo", period, description, quantity, unit, "unitPrice", "totalAmount", "updatedAt")
		VALUES ($1, $7, 'apartment-1', '2022-05-01', '2022-05-31', $2, $3, $4, 'm3', $5, $6, now())`
	for i, c := range st.UtilityPageCharges() {
		exec(charge, c.Period+"-"+c.Description, c.Period, c.Description, c.Quantity, c.UnitPrice, c.TotalAmount, i+1)
	}
	exec(charge, "alloc-202512", "202512", "Wyrównanie zaliczek CW", -32, 1, -32, 99)
	return store.NewSettlements(db), exec
}

func checkedUtility(status settlements.RecordStatus) settlements.CheckedRecord {
	rec := st.ParsedUtilityRecord(st.UtilityPageOptions{})
	apt := st.FixtureApartment()
	matched := settlements.MatchedRecord{
		SettlementRecord: settlements.SettlementRecord{Type: settlements.DocumentUtility, Utility: rec},
		ApartmentLabel:   rec.ApartmentExternalID, Apartment: &apt,
	}
	record := settlements.CheckedRecord{MatchedRecord: matched, Status: status}
	return record
}

func checkedAnnual() settlements.CheckedRecord {
	rec := st.ParsedAnnualRecord(st.AnnualPageOptions{})
	apt := st.FixtureApartment()
	matched := settlements.MatchedRecord{
		SettlementRecord: settlements.SettlementRecord{Type: settlements.DocumentAnnual, Annual: rec},
		ApartmentLabel:   rec.ApartmentLabel, Apartment: &apt,
	}
	return settlements.CheckedRecord{MatchedRecord: matched, Status: settlements.StatusNew}
}

func TestImportReads(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()

	byExternal, err := s.CandidatesByExternalID(ctx, "TST01-TST01-00000-00001M")
	if err != nil || len(byExternal) != 1 || byExternal[0].ID != "apartment-1" {
		t.Fatalf("byExternal = %+v err = %v", byExternal, err)
	}
	byAddress, err := s.CandidatesByAddress(ctx, settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"})
	if err != nil || len(byAddress) != 1 || byAddress[0].ID != "apartment-1" {
		t.Fatalf("byAddress = %+v err = %v", byAddress, err)
	}
	charges, err := s.ApartmentCharges(ctx, "apartment-1", []string{"202205"})
	if err != nil || len(charges) != 1 || charges[0].Description != "Zaliczka CW" {
		t.Fatalf("charges = %+v err = %v", charges, err)
	}
	community, err := s.CommunityCharges(ctx, "hoa-1", 2025)
	if err != nil || len(community) == 0 {
		t.Fatalf("community = %+v err = %v", community, err)
	}
	foundAlloc := false
	for _, c := range community {
		if c.Description == "Wyrównanie zaliczek CW" && c.Allocated {
			foundAlloc = true
		}
	}
	if !foundAlloc {
		t.Errorf("community = %+v, want the allocated description", community)
	}
	if same, err := s.OverlappingPeriods(context.Background(), settlements.DocumentUtility, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}, nil); err != nil || len(same) != 0 {
		t.Errorf("same period = %+v err = %v, want no overlap with itself", same, err)
	}
}

func TestImportWriteAndReplace(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	file := store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}
	if err := s.SaveFile(ctx, file, importNow); err != nil {
		t.Fatal(err)
	}

	content, err := s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	if err != nil || content == nil {
		t.Fatalf("content = %+v err = %v", content, err)
	}
	rec := checkedUtility(settlements.StatusNew)
	if settlements.CanonicalUtilityContent(*content) != settlements.CanonicalContent(rec.SettlementRecord) {
		t.Errorf("stored content %s differs from the parsed record", settlements.CanonicalUtilityContent(*content))
	}
	if len(content.Lines) != 2 || len(content.Summaries) != 1 || len(content.Readings) != 1 {
		t.Errorf("content = %+v, want 2 lines, 1 summary, 1 reading", content)
	}

	overlapping, err := s.OverlappingPeriods(ctx, settlements.DocumentUtility, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-06-01", PeriodTo: "2022-10-31"}, nil)
	if err != nil || len(overlapping) != 1 {
		t.Fatalf("overlapping = %+v err = %v, want the stored period", overlapping, err)
	}
	history, err := s.MeterHistory(ctx, rec.Utility.Readings, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}, nil)
	if err != nil || len(history) != 0 {
		t.Fatalf("history = %+v err = %v, want the record itself left out", history, err)
	}

	// A changed record replaces the header and the children.
	changed := checkedUtility(settlements.StatusChanged)
	changed.Utility.TotalAmount = changed.Utility.TotalAmount.Add(changed.Utility.TotalAmount)
	if err := s.SaveFile(ctx, store.FileRecords{FileName: "media2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow); err != nil {
		t.Fatal(err)
	}
	content, err = s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	if err != nil || content == nil || len(content.Lines) != 2 {
		t.Fatalf("content after update = %+v err = %v", content, err)
	}
	if settlements.CanonicalUtilityContent(*content) == settlements.CanonicalContent(rec.SettlementRecord) {
		t.Error("the changed total was not stored")
	}

	// A clean import removes the period and writes the annual record.
	scopes := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	count, err := s.CountReplaced(ctx, scopes)
	if err != nil || count != 1 {
		t.Fatalf("count = %d err = %v, want 1", count, err)
	}
	annual := checkedAnnual()
	removedUtility, removedAnnual, err := s.ReplaceAll(ctx, scopes, []store.FileRecords{
		{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{annual}},
	}, importNow)
	if err != nil || removedUtility != 1 || removedAnnual != 0 {
		t.Fatalf("removed = %d %d err = %v", removedUtility, removedAnnual, err)
	}
	content, err = s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	if err != nil || content != nil {
		t.Errorf("utility after clean = %+v err = %v, want removed", content, err)
	}
	annualContent, err := s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	if err != nil || annualContent == nil || len(annualContent.Items) != 1 {
		t.Errorf("annual = %+v err = %v", annualContent, err)
	}

	// A failing write rolls the clean import back.
	bad := checkedAnnual()
	bad.Apartment = nil
	_, _, err = s.ReplaceAll(ctx, scopes, []store.FileRecords{
		{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{bad}},
	}, importNow)
	if err == nil {
		t.Fatal("want an error for a record without an apartment")
	}
	annualContent, err = s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	if err != nil || annualContent == nil {
		t.Errorf("annual after rollback = %+v err = %v, want kept", annualContent, err)
	}
}

func TestImportSaveNewTwiceFailsInTransaction(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	file := store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}
	if err := s.SaveFile(ctx, file, importNow); err != nil {
		t.Fatal(err)
	}
	other := checkedAnnual()
	otherRec := checkedUtility(settlements.StatusNew)
	err := s.SaveFile(ctx, store.FileRecords{FileName: "x.pdf", Records: []settlements.CheckedRecord{other, otherRec}}, importNow)
	if err == nil {
		t.Fatal("want a unique violation for the duplicate utility settlement")
	}
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unexpected: %v", err)
	}
	annualContent, err := s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	if err != nil || annualContent != nil {
		t.Errorf("annual = %+v err = %v, want the whole file rolled back", annualContent, err)
	}
}
