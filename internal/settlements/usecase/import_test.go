package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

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
	s := utilityService(utilityImporter())
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	file := result.Data.Files[0]
	if file.FileName != "media.pdf" || file.DocumentType == nil || *file.DocumentType != settlements.DocumentUtility {
		t.Errorf("file = %+v", file)
	}
	if len(file.Errors) != 0 || len(file.Records) != 1 {
		t.Fatalf("file = %+v", file)
	}
	record := file.Records[0]
	if record.Key == "" || record.Status != settlements.StatusNew || record.PrintedOwner != "Kowalska Anna" ||
		record.ApartmentExternalID == nil || *record.ApartmentExternalID != "TST01-TST01-00000-00001M" ||
		record.MatchedOwner == nil || *record.MatchedOwner != "Kowalska Anna" || record.TotalAmount != "-150.40" {
		t.Errorf("record = %+v", record)
	}
	if result.Data.Removals != 0 {
		t.Errorf("removals = %d, want 0", result.Data.Removals)
	}
}

func TestPreviewNoMatch(t *testing.T) {
	imp := utilityImporter()
	imp.byExternal = nil
	s := utilityService(imp)
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	file := result.Data.Files[0]
	issue := findIssue(file.Errors, settlements.IssueMatch)
	if issue == nil || !strings.Contains(issue.Message, "nie ma takiego lokalu.") {
		t.Fatalf("errors = %v, want a match finding", file.Errors)
	}
	if len(file.Records) != 1 || file.Records[0].Status != settlements.StatusBlocked || file.Records[0].ApartmentExternalID != nil {
		t.Errorf("record = %+v, want blocked and unmatched", file.Records)
	}
}

func TestPreviewDuplicateAcrossFiles(t *testing.T) {
	s := utilityService(utilityImporter())
	uploads := []settlements.Upload{anaUpload("a.pdf"), anaUpload("b.pdf")}
	result := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	if !result.OK || len(result.Data.Files) != 2 {
		t.Fatalf("result = %+v", result)
	}
	for i, file := range result.Data.Files {
		issue := findIssue(file.Errors, settlements.IssueDuplicate)
		if issue == nil {
			t.Errorf("file %d errors = %v, want a duplicate finding", i, file.Errors)
		}
	}
}

func TestImportChangedNeedsConfirmation(t *testing.T) {
	rec := st.ParsedUtilityRecord(st.UtilityPageOptions{})
	stored := settlements.UtilityContentOf(rec)
	stored.TotalAmount = dec("999")
	imp := utilityImporter()
	imp.storedUtil = &stored
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	preview := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	if !preview.OK {
		t.Fatalf("preview = %+v", preview)
	}
	record := preview.Data.Files[0].Records[0]
	if record.Status != settlements.StatusChanged || len(record.Confirmations) != 1 || record.Confirmations[0] != settlements.ConfirmReplace {
		t.Fatalf("record = %+v, want changed with a replace confirmation", record)
	}

	result := s.ImportSettlements(context.Background(), uploads, nil, settlements.StandardImport, now)
	if !result.OK || result.Data.Success {
		t.Fatalf("result = %+v, want not successful without confirmation", result)
	}
	if findIssue(result.Data.Files[0].Errors, settlements.IssueConfirmation) == nil {
		t.Errorf("errors = %v, want a confirmation finding", result.Data.Files[0].Errors)
	}
	if len(imp.saved) != 0 {
		t.Errorf("saved = %+v, want nothing written", imp.saved)
	}

	given := []settlements.Confirmation{{Key: record.Key, Reason: settlements.ConfirmReplace}}
	result = s.ImportSettlements(context.Background(), uploads, given, settlements.StandardImport, now)
	if !result.OK || !result.Data.Success || !result.Data.Files[0].Imported {
		t.Fatalf("result = %+v, want imported after confirmation", result)
	}
	if result.Data.Files[0].Stats != (settlements.ImportStats{Updated: 1}) {
		t.Errorf("stats = %+v, want one updated", result.Data.Files[0].Stats)
	}
	if len(imp.saved) != 1 || len(imp.saved[0].Records) != 1 {
		t.Errorf("saved = %+v, want the changed record written", imp.saved)
	}
}

func TestImportUnchanged(t *testing.T) {
	stored := settlements.UtilityContentOf(st.ParsedUtilityRecord(st.UtilityPageOptions{}))
	imp := utilityImporter()
	imp.storedUtil = &stored
	s := utilityService(imp)
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, now)
	if !result.OK || !result.Data.Success || result.Data.Files[0].Stats != (settlements.ImportStats{Unchanged: 1}) {
		t.Fatalf("result = %+v, want one unchanged", result)
	}
	if len(imp.saved) != 1 || len(imp.saved[0].Records) != 0 {
		t.Errorf("saved = %+v, want a save with no records", imp.saved)
	}
}

func TestImportSaveFailure(t *testing.T) {
	imp := utilityImporter()
	imp.saveErr = errors.New("boom")
	s := utilityService(imp)
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, now)
	if !result.OK || result.Data.Success {
		t.Fatalf("result = %+v", result)
	}
	issue := findIssue(result.Data.Files[0].Errors, settlements.IssueDatabase)
	if issue == nil || issue.Message != "Nie udało się zapisać pliku. Ponów podgląd i spróbuj jeszcze raz." {
		t.Errorf("errors = %v, want the reference database finding", result.Data.Files[0].Errors)
	}
	if result.Data.Files[0].Imported {
		t.Error("file must not count as imported")
	}
}

func TestPreviewOverlapAndSkipValidation(t *testing.T) {
	imp := utilityImporter()
	imp.overlapping = []settlements.StoredPeriod{{PeriodFrom: "2022-01-01", PeriodTo: "2022-12-31"}}
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}

	result := s.PreviewSettlements(context.Background(), uploads, settlements.StandardImport)
	if !result.OK || findIssue(result.Data.Files[0].Errors, settlements.IssueOverlap) == nil {
		t.Fatalf("result = %+v, want an overlap error", result)
	}
	if result.Data.Files[0].Records[0].Status != settlements.StatusBlocked {
		t.Errorf("record = %+v, want blocked", result.Data.Files[0].Records[0])
	}

	skipped := s.PreviewSettlements(context.Background(), uploads, settlements.ImportOptions{SkipValidation: true})
	if !skipped.OK || findIssue(skipped.Data.Files[0].Warnings, settlements.IssueOverlap) == nil {
		t.Fatalf("skipped = %+v, want the overlap as a warning", skipped)
	}
	imported := s.ImportSettlements(context.Background(), uploads, nil, settlements.ImportOptions{SkipValidation: true}, now)
	if !imported.OK || !imported.Data.Success {
		t.Fatalf("imported = %+v, want imported without validation", imported)
	}
}

func TestPreviewAnnualNotVerified(t *testing.T) {
	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{st.FixtureApartment()}}
	s := &Service{Importer: imp, Reader: fakeReader{pages: pagesOf(st.AnnualPage(st.AnnualPageOptions{}))}}
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	if !result.OK {
		t.Fatalf("result = %+v", result)
	}
	file := result.Data.Files[0]
	if file.DocumentType == nil || *file.DocumentType != settlements.DocumentAnnual || len(file.Errors) != 0 {
		t.Fatalf("file = %+v", file)
	}
	if findIssue(file.Warnings, settlements.IssueNotVerified) == nil {
		t.Errorf("warnings = %v, want a not-verified warning", file.Warnings)
	}
	if len(file.Records) != 1 || file.Records[0].Status != settlements.StatusNew ||
		file.Records[0].ApartmentLabel != "Lipowa 5 / 1" {
		t.Errorf("records = %+v", file.Records)
	}
}

func TestCleanImportPreviewAndImport(t *testing.T) {
	imp := utilityImporter()
	imp.removed = 2
	s := utilityService(imp)
	uploads := []settlements.Upload{anaUpload("media.pdf")}
	options := settlements.ImportOptions{CleanImport: true}

	preview := s.PreviewSettlements(context.Background(), uploads, options)
	if !preview.OK || preview.Data.Removals != 2 {
		t.Fatalf("preview = %+v, want 2 removals", preview)
	}

	result := s.ImportSettlements(context.Background(), uploads, nil, options, now)
	if !result.OK || !result.Data.Success || result.Data.Removed != 2 {
		t.Fatalf("result = %+v, want success with 2 removed", result)
	}
	if result.Data.Files[0].Stats != (settlements.ImportStats{Created: 1}) {
		t.Errorf("stats = %+v, want one created", result.Data.Files[0].Stats)
	}
	if len(imp.replacedFor) != 1 || len(imp.replacedAt) != 1 || len(imp.saved) != 0 {
		t.Errorf("replaced = %+v files = %+v saved = %+v", imp.replacedFor, imp.replacedAt, imp.saved)
	}
}

func TestCleanImportAborted(t *testing.T) {
	imp := utilityImporter()
	imp.byExternal = nil
	s := utilityService(imp)
	options := settlements.ImportOptions{CleanImport: true}
	result := s.ImportSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, nil, options, now)
	if !result.OK || result.Data.Success || result.Data.Removed != 0 {
		t.Fatalf("result = %+v, want a rejected clean import", result)
	}
	if findIssue(result.Data.Files[0].Errors, settlements.IssueMatch) == nil {
		t.Errorf("errors = %v, want the match finding kept", result.Data.Files[0].Errors)
	}
	if len(imp.replacedAt) != 0 {
		t.Errorf("replaced = %+v, want nothing written", imp.replacedAt)
	}
}

func TestImportStoreFailureIsFailedResult(t *testing.T) {
	imp := utilityImporter()
	imp.err = errors.New("boom")
	s := utilityService(imp)
	result := s.PreviewSettlements(context.Background(), []settlements.Upload{anaUpload("media.pdf")}, settlements.StandardImport)
	if result.OK || result.Code != sharedusecase.CodeFailed || result.Message != previewFailedMessage {
		t.Errorf("result = %+v, want a failed preview", result)
	}
}
