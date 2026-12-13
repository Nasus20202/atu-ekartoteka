package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

type fakeReader struct{ pages []parse.Page }

func (f fakeReader) ReadPages([]byte) ([]parse.Page, error) { return f.pages, nil }

func pagesOf(pages ...st.FixturePage) []parse.Page {
	out := make([]parse.Page, len(pages))
	for i, page := range pages {
		items := make([]parse.Item, len(page))
		for j, row := range page {
			x, height := row.X, row.Size
			if x == 0 {
				x = st.FixtureLeft
			}
			if height == 0 {
				height = 9
			}
			items[j] = parse.Item{X: x, Y: float64(j * 10), Width: float64(len(row.Text) * 5), Height: height, Text: row.Text}
		}
		out[i] = parse.Page{Number: i + 1, Items: items}
	}
	return out
}

type fakeImporter struct {
	byExternal   []settlements.ApartmentCandidate
	byAddress    []settlements.ApartmentCandidate
	charges      []settlements.ChargeRow
	community    []settlements.CommunityCharges
	overlapping  []settlements.StoredPeriod
	history      []settlements.StoredReading
	storedUtil   *settlements.UtilityContent
	storedAnn    *settlements.AnnualContent
	removed      int
	saveErr      error
	overlapErr   error
	historyErr   error
	chargesErr   error
	communityErr error
	storedErr    error
	countErr     error
	replaceErr   error
	saved        []settlementsstore.FileRecords
	replacedFor  []settlements.ReplacedPeriods
	replacedAt   []settlementsstore.FileRecords
	err          error
}

func (f *fakeImporter) CandidatesByExternalID(context.Context, string) ([]settlements.ApartmentCandidate, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.byExternal, nil
}
func (f *fakeImporter) CandidatesByAddress(context.Context, settlements.ApartmentAddress) ([]settlements.ApartmentCandidate, error) {
	return f.byAddress, nil
}
func (f *fakeImporter) ApartmentCharges(context.Context, string, []string) ([]settlements.ChargeRow, error) {
	return f.charges, f.chargesErr
}
func (f *fakeImporter) CommunityCharges(context.Context, string, int) ([]settlements.CommunityCharges, error) {
	return f.community, f.communityErr
}
func (f *fakeImporter) OverlappingPeriods(context.Context, settlements.DocumentType, settlements.ApartmentCandidate, settlements.StoredPeriod, []settlements.ReplacedPeriods) ([]settlements.StoredPeriod, error) {
	return f.overlapping, f.overlapErr
}
func (f *fakeImporter) MeterHistory(context.Context, []settlements.MeterRow, settlements.ApartmentCandidate, settlements.StoredPeriod, []settlements.ReplacedPeriods) ([]settlements.StoredReading, error) {
	return f.history, f.historyErr
}
func (f *fakeImporter) StoredUtilityContent(context.Context, string, settlements.StoredPeriod) (*settlements.UtilityContent, error) {
	return f.storedUtil, f.storedErr
}
func (f *fakeImporter) StoredAnnualContent(context.Context, string, settlements.StoredPeriod) (*settlements.AnnualContent, error) {
	return f.storedAnn, f.storedErr
}
func (f *fakeImporter) CountReplaced(context.Context, []settlements.ReplacedPeriods) (int, error) {
	return f.removed, f.countErr
}
func (f *fakeImporter) SaveFile(_ context.Context, file settlementsstore.FileRecords, _ time.Time) error {
	f.saved = append(f.saved, file)
	return f.saveErr
}
func (f *fakeImporter) ReplaceAll(_ context.Context, scopes []settlements.ReplacedPeriods, files []settlementsstore.FileRecords, _ time.Time) (int, int, error) {
	f.replacedFor, f.replacedAt = scopes, files
	if f.replaceErr != nil {
		return 0, 0, f.replaceErr
	}
	return f.removed, 0, nil
}

func utilityService(imp *fakeImporter) *Service {
	reader := fakeReader{pages: pagesOf(st.UtilityPage(st.UtilityPageOptions{}))}
	return &Service{Importer: imp, Reader: reader}
}

func utilityImporter() *fakeImporter {
	apt := st.FixtureApartment()
	return &fakeImporter{byExternal: []settlements.ApartmentCandidate{apt}, charges: st.UtilityPageCharges()}
}

func anaUpload(name string) settlements.Upload {
	return settlements.Upload{FileName: name, Data: []byte("pdf")}
}

func findIssue(issues []settlements.Issue, kind settlements.IssueKind) *settlements.Issue {
	for i := range issues {
		if issues[i].Kind == kind {
			return &issues[i]
		}
	}
	return nil
}

func TestPreviewUtility(t *testing.T) {
	t.Parallel()
	s := utilityService(utilityImporter())
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	require.True(t, result.OK, "result = %+v", result)
	file := result.Data.Files[0]
	assert.Equal(t, "media.pdf", file.FileName, "file = %+v", file)
	assert.NotNil(t, file.DocumentType, "file = %+v", file)
	assert.Equal(t, settlements.DocumentUtility, *file.DocumentType, "file = %+v", file)
	require.Equal(t, 0, len(file.Errors), "file = %+v", file)
	require.Equal(t, 1, len(file.Records), "file = %+v", file)
	record := file.Records[0]
	assert.NotEqual(t, "", record.Key, "record = %+v", record)
	assert.Equal(t, settlements.StatusNew, record.Status, "record = %+v", record)
	assert.Equal(t, "Kowalska Anna", record.PrintedOwner, "record = %+v", record)
	assert.NotNil(t, record.ApartmentExternalID, "record = %+v", record)
	assert.Equal(t, "TST01-TST01-00000-00001M", *record.ApartmentExternalID, "record = %+v", record)
	assert.NotNil(t, record.MatchedOwner, "record = %+v", record)
	assert.Equal(t, "Kowalska Anna", *record.MatchedOwner, "record = %+v", record)
	assert.Equal(t, "-150.40", record.TotalAmount, "record = %+v", record)
	assert.Equal(t, 0, result.Data.Removals, "removals = %d, want 0", result.Data.Removals)
}

func TestPreviewNoMatch(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.byExternal = nil
	s := utilityService(imp)
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	require.True(t, result.OK, "result = %+v", result)
	file := result.Data.Files[0]
	issue := findIssue(file.Errors, settlements.IssueMatch)
	require.NotNil(t, issue, "errors = %v, want a match finding", file.Errors)
	require.True(t, strings.Contains(issue.Message, "nie ma takiego lokalu."), "errors = %v, want a match finding", file.Errors)
	assert.Equal(t, 1, len(file.Records), "record = %+v, want blocked and unmatched", file.Records)
	assert.Equal(t, settlements.StatusBlocked, file.Records[0].Status, "record = %+v, want blocked and unmatched", file.Records)
	assert.Nil(t, file.Records[0].ApartmentExternalID, "record = %+v, want blocked and unmatched", file.Records)
}

func TestPreviewDuplicateAcrossFiles(t *testing.T) {
	t.Parallel()
	s := utilityService(utilityImporter())
	uploads := []settlements.Upload{anaUpload("a.pdf"), anaUpload("b.pdf")}
	result := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	require.True(t, result.OK, "result = %+v", result)
	require.Equal(t, 2, len(result.Data.Files), "result = %+v", result)
	for i, file := range result.Data.Files {
		issue := findIssue(file.Errors, settlements.IssueDuplicate)
		assert.NotNil(t, issue, "file %d errors = %v, want a duplicate finding", i, file.Errors)
	}
}

func TestImportChangedNeedsConfirmation(t *testing.T) {
	t.Parallel()
	rec := st.ParsedUtilityRecord(st.UtilityPageOptions{})
	stored := settlements.UtilityContentOf(rec)
	stored.TotalAmount = dec("999")
	imp := utilityImporter()
	imp.storedUtil = &stored
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	preview := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	require.True(t, preview.OK, "preview = %+v", preview)
	record := preview.Data.Files[0].Records[0]
	require.Equal(t, settlements.StatusChanged, record.Status, "record = %+v, want changed with a replace confirmation", record)
	require.Equal(t, 1, len(record.Confirmations), "record = %+v, want changed with a replace confirmation", record)
	require.Equal(t, settlements.ConfirmReplace, record.Confirmations[0], "record = %+v, want changed with a replace confirmation", record)

	result := s.ImportSettlements(context.Background(), uploads, nil, settlements.StandardImport, now)
	require.True(t, result.OK, "result = %+v, want not successful without confirmation", result)
	require.False(t, result.Data.Success, "result = %+v, want not successful without confirmation", result)
	assert.NotNil(t, findIssue(result.Data.Files[0].Errors, settlements.IssueConfirmation), "errors = %v, want a confirmation finding", result.Data.Files[0].Errors)
	assert.Equal(t, 0, len(imp.saved), "saved = %+v, want nothing written", imp.saved)

	given := []settlements.Confirmation{{Key: record.Key, Reason: settlements.ConfirmReplace}}
	result = s.ImportSettlements(context.Background(), uploads, given, settlements.StandardImport, now)
	require.True(t, result.OK, "result = %+v, want imported after confirmation", result)
	require.True(t, result.Data.Success, "result = %+v, want imported after confirmation", result)
	require.True(t, result.Data.Files[0].Imported, "result = %+v, want imported after confirmation", result)
	assert.Equal(t, (settlements.ImportStats{Updated: 1}), result.Data.Files[0].Stats, "stats = %+v, want one updated", result.Data.Files[0].Stats)
	assert.Equal(t, 1, len(imp.saved), "saved = %+v, want the changed record written", imp.saved)
	assert.Equal(t, 1, len(imp.saved[0].Records), "saved = %+v, want the changed record written", imp.saved)
}

func TestImportUnchanged(t *testing.T) {
	t.Parallel()
	stored := settlements.UtilityContentOf(st.ParsedUtilityRecord(st.UtilityPageOptions{}))
	imp := utilityImporter()
	imp.storedUtil = &stored
	s := utilityService(imp)
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, now)
	require.True(t, result.OK, "result = %+v, want one unchanged", result)
	require.True(t, result.Data.Success, "result = %+v, want one unchanged", result)
	require.Equal(t, (settlements.ImportStats{Unchanged: 1}), result.Data.Files[0].Stats, "result = %+v, want one unchanged", result)
	assert.Equal(t, 1, len(imp.saved), "saved = %+v, want a save with no records", imp.saved)
	assert.Equal(t, 0, len(imp.saved[0].Records), "saved = %+v, want a save with no records", imp.saved)
}

func TestImportSaveFailure(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.saveErr = errors.New("boom")
	s := utilityService(imp)
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, now)
	require.True(t, result.OK, "result = %+v", result)
	require.False(t, result.Data.Success, "result = %+v", result)
	issue := findIssue(result.Data.Files[0].Errors, settlements.IssueDatabase)
	assert.NotNil(t, issue, "errors = %v, want the reference database finding", result.Data.Files[0].Errors)
	assert.Equal(t, "Nie udało się zapisać pliku. Ponów podgląd i spróbuj jeszcze raz.", issue.Message, "errors = %v, want the reference database finding", result.Data.Files[0].Errors)
	assert.False(t, result.Data.Files[0].Imported, "file must not count as imported")
}

func TestPreviewOverlapAndSkipValidation(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.overlapping = []settlements.StoredPeriod{{PeriodFrom: "2022-01-01", PeriodTo: "2022-12-31"}}
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	result := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	require.True(t, result.OK, "result = %+v, want an overlap error", result)
	require.NotNil(t, findIssue(result.Data.Files[0].Errors, settlements.IssueOverlap), "result = %+v, want an overlap error", result)
	assert.Equal(t, settlements.StatusBlocked, result.Data.Files[0].Records[0].Status, "record = %+v, want blocked", result.Data.Files[0].Records[0])

	skipped := s.PreviewSettlements(context.Background(), uploads, settlements.ImportOptions{SkipValidation: true})
	require.True(t, skipped.OK, "skipped = %+v, want the overlap as a warning", skipped)
	require.NotNil(t, findIssue(skipped.Data.Files[0].Warnings, settlements.IssueOverlap), "skipped = %+v, want the overlap as a warning", skipped)
	imported := s.ImportSettlements(context.Background(), uploads, nil, settlements.ImportOptions{SkipValidation: true}, now)
	require.True(t, imported.OK, "imported = %+v, want imported without validation", imported)
	require.True(t, imported.Data.Success, "imported = %+v, want imported without validation", imported)
}

func TestPreviewAnnualNotVerified(t *testing.T) {
	t.Parallel()
	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{st.FixtureApartment()}}
	s := &Service{Importer: imp, Reader: fakeReader{pages: pagesOf(st.AnnualPage(st.AnnualPageOptions{}))}}
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	require.True(t, result.OK, "result = %+v", result)
	file := result.Data.Files[0]
	require.NotNil(t, file.DocumentType, "file = %+v", file)
	require.Equal(t, settlements.DocumentAnnual, *file.DocumentType, "file = %+v", file)
	require.Equal(t, 0, len(file.Errors), "file = %+v", file)
	assert.NotNil(t, findIssue(file.Warnings, settlements.IssueNotVerified), "warnings = %v, want a not-verified warning", file.Warnings)
	assert.Equal(t, 1, len(file.Records), "records = %+v", file.Records)
	assert.Equal(t, settlements.StatusNew, file.Records[0].Status, "records = %+v", file.Records)
	assert.Equal(t, "Lipowa 5 / 1", file.Records[0].ApartmentLabel, "records = %+v", file.Records)
}

func TestCleanImportPreviewAndImport(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.removed = 2
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}
	options := settlements.ImportOptions{CleanImport: true}

	preview := s.PreviewSettlements(context.Background(), uploads, options)
	require.True(t, preview.OK, "preview = %+v, want 2 removals", preview)
	require.Equal(t, 2, preview.Data.Removals, "preview = %+v, want 2 removals", preview)

	result := s.ImportSettlements(context.Background(), uploads, nil, options, now)
	require.True(t, result.OK, "result = %+v, want success with 2 removed", result)
	require.True(t, result.Data.Success, "result = %+v, want success with 2 removed", result)
	require.Equal(t, 2, result.Data.Removed, "result = %+v, want success with 2 removed", result)
	assert.Equal(t, (settlements.ImportStats{Created: 1}), result.Data.Files[0].Stats, "stats = %+v, want one created", result.Data.Files[0].Stats)
	assert.Equal(t, 1, len(imp.replacedFor), "replaced = %+v files = %+v saved = %+v", imp.replacedFor, imp.replacedAt, imp.saved)
	assert.Equal(t, 1, len(imp.replacedAt), "replaced = %+v files = %+v saved = %+v", imp.replacedFor, imp.replacedAt, imp.saved)
	assert.Equal(t, 0, len(imp.saved), "replaced = %+v files = %+v saved = %+v", imp.replacedFor, imp.replacedAt, imp.saved)
}

func TestCleanImportAborted(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.byExternal = nil
	s := utilityService(imp)
	options := settlements.ImportOptions{CleanImport: true}
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, options, now)
	require.True(t, result.OK, "result = %+v, want a rejected clean import", result)
	require.False(t, result.Data.Success, "result = %+v, want a rejected clean import", result)
	require.Equal(t, 0, result.Data.Removed, "result = %+v, want a rejected clean import", result)
	assert.NotNil(t, findIssue(result.Data.Files[0].Errors, settlements.IssueMatch), "errors = %v, want the match finding kept", result.Data.Files[0].Errors)
	assert.Equal(t, 0, len(imp.replacedAt), "replaced = %+v, want nothing written", imp.replacedAt)
}

func TestImportStoreFailureIsFailedResult(t *testing.T) {
	t.Parallel()
	imp := utilityImporter()
	imp.err = errors.New("boom")
	s := utilityService(imp)
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	assert.False(t, result.OK, "result = %+v, want a failed preview", result)
	assert.Equal(t, sharedusecase.CodeFailed, result.Code, "result = %+v, want a failed preview", result)
	assert.Equal(t, previewFailedMessage, result.Message, "result = %+v, want a failed preview", result)
}
