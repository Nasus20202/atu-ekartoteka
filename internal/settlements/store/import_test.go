package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		_, err := db.Writer().Exec(ctx, sql, args...)
		require.NoError(t, err)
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
	require.NoError(t, err, "byExternal = %+v err = %v", byExternal, err)
	require.Equal(t, 1, len(byExternal), "byExternal = %+v err = %v", byExternal, err)
	require.Equal(t, "apartment-1", byExternal[0].ID, "byExternal = %+v err = %v", byExternal, err)
	byAddress, err := s.CandidatesByAddress(ctx, settlements.ApartmentAddress{Street: "Lipowa", Building: "5", Number: "1"})
	require.NoError(t, err, "byAddress = %+v err = %v", byAddress, err)
	require.Equal(t, 1, len(byAddress), "byAddress = %+v err = %v", byAddress, err)
	require.Equal(t, "apartment-1", byAddress[0].ID, "byAddress = %+v err = %v", byAddress, err)
	charges, err := s.ApartmentCharges(ctx, "apartment-1", []string{"202205"})
	require.NoError(t, err, "charges = %+v err = %v", charges, err)
	require.Equal(t, 1, len(charges), "charges = %+v err = %v", charges, err)
	require.Equal(t, "Zaliczka CW", charges[0].Description, "charges = %+v err = %v", charges, err)
	community, err := s.CommunityCharges(ctx, "hoa-1", 2025)
	require.NoError(t, err, "community = %+v err = %v", community, err)
	require.NotEqual(t, 0, len(community), "community = %+v err = %v", community, err)
	foundAlloc := false
	for _, c := range community {
		if c.Description == "Wyrównanie zaliczek CW" && c.Allocated {
			foundAlloc = true
		}
	}
	assert.True(t, foundAlloc, "community = %+v, want the allocated description", community)
	same, err := s.OverlappingPeriods(context.Background(), settlements.DocumentUtility, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}, nil)
	assert.NoError(t, err, "same period = %+v err = %v, want no overlap with itself", same, err)
	assert.Equal(t, 0, len(same), "same period = %+v err = %v, want no overlap with itself", same, err)
}

func TestImportWriteAndReplace(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	file := store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}
	err := s.SaveFile(ctx, file, importNow)
	require.NoError(t, err)

	content, err := s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	require.NoError(t, err, "content = %+v err = %v", content, err)
	require.NotNil(t, content, "content = %+v err = %v", content, err)
	rec := checkedUtility(settlements.StatusNew)
	assert.Equal(t, settlements.CanonicalContent(rec.SettlementRecord), settlements.CanonicalUtilityContent(*content), "stored content %s differs from the parsed record", settlements.CanonicalUtilityContent(*content))
	assert.Equal(t, 2, len(content.Lines), "content = %+v, want 2 lines, 1 summary, 1 reading", content)
	assert.Equal(t, 1, len(content.Summaries), "content = %+v, want 2 lines, 1 summary, 1 reading", content)
	assert.Equal(t, 1, len(content.Readings), "content = %+v, want 2 lines, 1 summary, 1 reading", content)

	overlapping, err := s.OverlappingPeriods(ctx, settlements.DocumentUtility, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-06-01", PeriodTo: "2022-10-31"}, nil)
	require.NoError(t, err, "overlapping = %+v err = %v, want the stored period", overlapping, err)
	require.Equal(t, 1, len(overlapping), "overlapping = %+v err = %v, want the stored period", overlapping, err)
	history, err := s.MeterHistory(ctx, rec.Utility.Readings, st.FixtureApartment(),
		settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}, nil)
	require.NoError(t, err, "history = %+v err = %v, want the record itself left out", history, err)
	require.Equal(t, 0, len(history), "history = %+v err = %v, want the record itself left out", history, err)

	// A changed record replaces the header and the children.
	changed := checkedUtility(settlements.StatusChanged)
	changed.Utility.TotalAmount = changed.Utility.TotalAmount.Add(changed.Utility.TotalAmount)
	err = s.SaveFile(ctx, store.FileRecords{FileName: "media2.pdf", Records: []settlements.CheckedRecord{changed}}, importNow)
	require.NoError(t, err)
	content, err = s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	require.NoError(t, err, "content after update = %+v err = %v", content, err)
	require.NotNil(t, content, "content after update = %+v err = %v", content, err)
	require.Equal(t, 2, len(content.Lines), "content after update = %+v err = %v", content, err)
	assert.NotEqual(t, settlements.CanonicalContent(rec.SettlementRecord), settlements.CanonicalUtilityContent(*content), "the changed total was not stored")

	// A clean import removes the period and writes the annual record.
	scopes := []settlements.ReplacedPeriods{{
		Type: settlements.DocumentUtility, HomeownersAssociationID: "hoa-1",
		Periods: []settlements.StoredPeriod{{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"}},
	}}
	count, err := s.CountReplaced(ctx, scopes)
	require.NoError(t, err, "count = %d err = %v, want 1", count, err)
	require.Equal(t, 1, count, "count = %d err = %v, want 1", count, err)
	annual := checkedAnnual()
	removedUtility, removedAnnual, err := s.ReplaceAll(ctx, scopes, []store.FileRecords{
		{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{annual}},
	}, importNow)
	require.NoError(t, err, "removed = %d %d err = %v", removedUtility, removedAnnual, err)
	require.Equal(t, 1, removedUtility, "removed = %d %d err = %v", removedUtility, removedAnnual, err)
	require.Equal(t, 0, removedAnnual, "removed = %d %d err = %v", removedUtility, removedAnnual, err)
	content, err = s.StoredUtilityContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2022-05-01", PeriodTo: "2022-09-30"})
	assert.NoError(t, err, "utility after clean = %+v err = %v, want removed", content, err)
	assert.Nil(t, content, "utility after clean = %+v err = %v, want removed", content, err)
	annualContent, err := s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	assert.NoError(t, err, "annual = %+v err = %v", annualContent, err)
	assert.NotNil(t, annualContent, "annual = %+v err = %v", annualContent, err)
	assert.Equal(t, 1, len(annualContent.Items), "annual = %+v err = %v", annualContent, err)

	// A failing write rolls the clean import back.
	bad := checkedAnnual()
	bad.Apartment = nil
	_, _, err = s.ReplaceAll(ctx, scopes, []store.FileRecords{
		{FileName: "roczne.pdf", Records: []settlements.CheckedRecord{bad}},
	}, importNow)
	require.NotNil(t, err, "want an error for a record without an apartment")
	annualContent, err = s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	assert.NoError(t, err, "annual after rollback = %+v err = %v, want kept", annualContent, err)
	assert.NotNil(t, annualContent, "annual after rollback = %+v err = %v, want kept", annualContent, err)
}

func TestImportSaveNewTwiceFailsInTransaction(t *testing.T) {
	s, _ := seedImport(t)
	ctx := context.Background()
	file := store.FileRecords{FileName: "media.pdf", Records: []settlements.CheckedRecord{checkedUtility(settlements.StatusNew)}}
	err := s.SaveFile(ctx, file, importNow)
	require.NoError(t, err)
	other := checkedAnnual()
	otherRec := checkedUtility(settlements.StatusNew)
	err = s.SaveFile(ctx, store.FileRecords{FileName: "x.pdf", Records: []settlements.CheckedRecord{other, otherRec}}, importNow)
	require.NotNil(t, err, "want a unique violation for the duplicate utility settlement")
	require.False(t, errors.Is(err, context.DeadlineExceeded), "unexpected: %v", err)
	annualContent, err := s.StoredAnnualContent(ctx, "apartment-1", settlements.StoredPeriod{PeriodFrom: "2025-01-01", PeriodTo: "2025-12-31"})
	assert.NoError(t, err, "annual = %+v err = %v, want the whole file rolled back", annualContent, err)
	assert.Nil(t, annualContent, "annual = %+v err = %v, want the whole file rolled back", annualContent, err)
}
