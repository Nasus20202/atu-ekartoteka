package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

var errImporterBoom = errors.New("importer down")

func TestPreviewStoreFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	cases := map[string]func(*fakeImporter){
		"overlap":   func(f *fakeImporter) { f.overlapErr = errImporterBoom },
		"charges":   func(f *fakeImporter) { f.chargesErr = errImporterBoom },
		"history":   func(f *fakeImporter) { f.historyErr = errImporterBoom },
		"stored":    func(f *fakeImporter) { f.storedErr = errImporterBoom },
		"candidate": func(f *fakeImporter) { f.err = errImporterBoom },
	}
	for name, mutate := range cases {
		imp := utilityImporter()
		mutate(imp)
		s := utilityService(imp)
		r := s.PreviewSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
		assert.False(t, r.OK, "%s: %+v, want failed preview", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "%s: %+v, want failed preview", name, r)
		assert.Equal(t, previewFailedMessage, r.Message, "%s: %+v, want failed preview", name, r)
		r2 := s.ImportSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, time.Now())
		assert.False(t, r2.OK, "%s import: %+v, want failed import", name, r2)
		assert.Equal(t, sharedusecase.CodeFailed, r2.Code, "%s import: %+v, want failed import", name, r2)
		assert.Equal(t, importFailedMessage, r2.Message, "%s import: %+v, want failed import", name, r2)
	}
}

func TestPreviewAnnualStoreFailures(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	annualService := func(imp *fakeImporter) *Service {
		return &Service{Importer: imp, Reader: fakeReader{pages: pagesOf(st.AnnualPage(st.AnnualPageOptions{}))}}
	}
	apt := st.FixtureApartment()
	for name, mutate := range map[string]func(*fakeImporter){
		"community": func(f *fakeImporter) { f.communityErr = errImporterBoom },
		"charges":   func(f *fakeImporter) { f.chargesErr = errImporterBoom },
		"stored":    func(f *fakeImporter) { f.storedErr = errImporterBoom },
	} {
		imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{apt}}
		mutate(imp)
		r := annualService(imp).PreviewSettlements(ctx, []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
		assert.False(t, r.OK, "%s: %+v, want failed preview", name, r)
		assert.Equal(t, sharedusecase.CodeFailed, r.Code, "%s: %+v, want failed preview", name, r)
	}

	// A malformed item period fails the annual charge check outright.
	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{apt}}
	svc := annualService(imp)
	rec := st.ParsedAnnualRecord(st.AnnualPageOptions{})
	require.NotNil(t, rec, "annual fixture must carry items")
	require.NotEqual(t, 0, len(rec.Items), "annual fixture must carry items")
	rec.Items[0].PeriodTo = "abcd-01-01"
	matched := &settlements.MatchedRecord{
		SettlementRecord: settlements.SettlementRecord{Type: settlements.DocumentAnnual, Annual: rec},
		Apartment:        &apt,
	}
	_, err := svc.checkRecord(ctx, matched, "roczne.pdf", settlements.StandardImport, nil)
	assert.NotNil(t, err, "malformed item period must fail the check")
}

func TestCleanImportCountFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	imp := utilityImporter()
	imp.countErr = errImporterBoom
	s := utilityService(imp)
	options := settlements.StandardImport
	options.CleanImport = true
	r := s.PreviewSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, options)
	assert.False(t, r.OK, "clean preview count failure = %+v", r)
	assert.Equal(t, sharedusecase.CodeFailed, r.Code, "clean preview count failure = %+v", r)
}

func TestPreviewAnnualCompareWithStored(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	apt := st.FixtureApartment()
	rec := st.ParsedAnnualRecord(st.AnnualPageOptions{})
	require.NotNil(t, rec, "annual fixture missing")
	stored := settlements.AnnualContentOf(rec)

	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{apt}, storedAnn: &stored}
	svc := &Service{Importer: imp, Reader: fakeReader{pages: pagesOf(st.AnnualPage(st.AnnualPageOptions{}))}}
	r := svc.PreviewSettlements(ctx, []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	require.True(t, r.OK, "preview = %+v", r.Data.Files)
	got := r.Data.Files[0].Records[0].Status
	assert.Equal(t, settlements.StatusUnchanged, got, "status = %q, want unchanged", got)

	// A different stored total reads as changed and needs confirmation.
	imp.storedAnn.TotalAmount = imp.storedAnn.TotalAmount.Add(imp.storedAnn.TotalAmount)
	r = svc.PreviewSettlements(ctx, []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	require.True(t, r.OK, "preview changed = %+v", r.Data.Files)
	record := r.Data.Files[0].Records[0]
	assert.Equal(t, settlements.StatusChanged, record.Status, "status = %q, want changed", record.Status)
	foundReplace := false
	for _, c := range record.Confirmations {
		if c == settlements.ConfirmReplace {
			foundReplace = true
		}
	}
	assert.True(t, foundReplace, "confirmations = %v, want the replace confirmation", record.Confirmations)
}

func TestCheckFileNilIssuesAndEntriesOf(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	svc := &Service{}
	checked, err := svc.checkFile(ctx, settlements.PreparedFile{FileName: "leer.pdf"}, settlements.StandardImport, nil)
	require.NoError(t, err)
	assert.NotNil(t, checked.Issues, "checked = %+v, want empty non-nil issues", checked)
	assert.Equal(t, 0, len(checked.Records), "checked = %+v, want empty non-nil issues", checked)
	checked, err = svc.checkFile(ctx, settlements.PreparedFile{FileName: "leer.pdf"}, settlements.ImportOptions{SkipValidation: true}, nil)
	assert.NoError(t, err, "skip-validation checked = %+v %v", checked, err)
	assert.NotNil(t, checked.Issues, "skip-validation checked = %+v %v", checked, err)

	got := entriesOf(settlements.ParsedDocument{})
	assert.Equal(t, 0, len(got), "entriesOf empty = %+v", got)
	utility := settlements.DocumentUtility
	doc := settlements.ParsedDocument{Type: &utility, UtilityRecords: []settlements.ParsedUtilityRecord{{ApartmentExternalID: "a1"}}}
	got = entriesOf(doc)
	assert.Equal(t, 1, len(got), "entriesOf utility = %+v", got)
	assert.NotNil(t, got[0].Utility, "entriesOf utility = %+v", got)
	annual := settlements.DocumentAnnual
	doc = settlements.ParsedDocument{Type: &annual, AnnualRecords: []settlements.ParsedAnnualRecord{{ApartmentLabel: "a1"}}}
	got = entriesOf(doc)
	assert.Equal(t, 1, len(got), "entriesOf annual = %+v", got)
	assert.NotNil(t, got[0].Annual, "entriesOf annual = %+v", got)
}

func TestCleanImportReplaceFailure(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	imp := utilityImporter()
	imp.replaceErr = errImporterBoom
	s := utilityService(imp)
	options := settlements.StandardImport
	options.CleanImport = true
	r := s.ImportSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, nil, options, time.Now())
	require.True(t, r.OK, "clean import result = %+v, want a rejected-run response", r)
	require.False(t, r.Data.Success, "success = %+v, want failure", r.Data)
	require.Equal(t, 1, len(r.Data.Files), "files = %+v, want the clean-import failure issue", r.Data.Files)
	require.NotEqual(t, 0, len(r.Data.Files[0].Errors), "files = %+v, want the clean-import failure issue", r.Data.Files)
	got := r.Data.Files[0].Errors[0].Message
	assert.Equal(t, cleanSaveFailed, got, "issue = %q, want %q", got, cleanSaveFailed)
}
