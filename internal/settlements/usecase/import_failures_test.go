package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	st "github.com/nasus20202/atu-ekartoteka/internal/settlements/settlementtest"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

var errImporterBoom = errors.New("importer down")

func TestPreviewStoreFailures(t *testing.T) {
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
		if r.OK || r.Code != sharedusecase.CodeFailed || r.Message != previewFailedMessage {
			t.Errorf("%s: %+v, want failed preview", name, r)
		}
		if r := s.ImportSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, nil, settlements.StandardImport, time.Now()); r.OK || r.Code != sharedusecase.CodeFailed || r.Message != importFailedMessage {
			t.Errorf("%s import: %+v, want failed import", name, r)
		}
	}
}

func TestPreviewAnnualStoreFailures(t *testing.T) {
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
		if r.OK || r.Code != sharedusecase.CodeFailed {
			t.Errorf("%s: %+v, want failed preview", name, r)
		}
	}

	// A malformed item period fails the annual charge check outright.
	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{apt}}
	svc := annualService(imp)
	rec := st.ParsedAnnualRecord(st.AnnualPageOptions{})
	if rec == nil || len(rec.Items) == 0 {
		t.Fatal("annual fixture must carry items")
	}
	rec.Items[0].PeriodTo = "abcd-01-01"
	matched := &settlements.MatchedRecord{
		SettlementRecord: settlements.SettlementRecord{Type: settlements.DocumentAnnual, Annual: rec},
		Apartment:        &apt,
	}
	if _, err := svc.checkRecord(ctx, matched, "roczne.pdf", settlements.StandardImport, nil); err == nil {
		t.Error("malformed item period must fail the check")
	}
}

func TestCleanImportCountFailure(t *testing.T) {
	ctx := context.Background()
	imp := utilityImporter()
	imp.countErr = errImporterBoom
	s := utilityService(imp)
	options := settlements.StandardImport
	options.CleanImport = true
	r := s.PreviewSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, options)
	if r.OK || r.Code != sharedusecase.CodeFailed {
		t.Errorf("clean preview count failure = %+v", r)
	}
}

func TestPreviewAnnualCompareWithStored(t *testing.T) {
	ctx := context.Background()
	apt := st.FixtureApartment()
	rec := st.ParsedAnnualRecord(st.AnnualPageOptions{})
	if rec == nil {
		t.Fatal("annual fixture missing")
	}
	stored := settlements.AnnualContentOf(rec)

	imp := &fakeImporter{byAddress: []settlements.ApartmentCandidate{apt}, storedAnn: &stored}
	svc := &Service{Importer: imp, Reader: fakeReader{pages: pagesOf(st.AnnualPage(st.AnnualPageOptions{}))}}
	r := svc.PreviewSettlements(ctx, []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	if !r.OK {
		t.Fatalf("preview = %+v", r.Data.Files)
	}
	if got := r.Data.Files[0].Records[0].Status; got != settlements.StatusUnchanged {
		t.Errorf("status = %q, want unchanged", got)
	}

	// A different stored total reads as changed and needs confirmation.
	imp.storedAnn.TotalAmount = imp.storedAnn.TotalAmount.Add(imp.storedAnn.TotalAmount)
	r = svc.PreviewSettlements(ctx, []settlements.Upload{anaUpload("roczne.pdf")}, settlements.StandardImport)
	if !r.OK {
		t.Fatalf("preview changed = %+v", r.Data.Files)
	}
	record := r.Data.Files[0].Records[0]
	if record.Status != settlements.StatusChanged {
		t.Errorf("status = %q, want changed", record.Status)
	}
	foundReplace := false
	for _, c := range record.Confirmations {
		if c == settlements.ConfirmReplace {
			foundReplace = true
		}
	}
	if !foundReplace {
		t.Errorf("confirmations = %v, want the replace confirmation", record.Confirmations)
	}
}

func TestCheckFileNilIssuesAndEntriesOf(t *testing.T) {
	ctx := context.Background()
	svc := &Service{}
	checked, err := svc.checkFile(ctx, settlements.PreparedFile{FileName: "leer.pdf"}, settlements.StandardImport, nil)
	if err != nil {
		t.Fatal(err)
	}
	if checked.Issues == nil || len(checked.Records) != 0 {
		t.Errorf("checked = %+v, want empty non-nil issues", checked)
	}
	checked, err = svc.checkFile(ctx, settlements.PreparedFile{FileName: "leer.pdf"}, settlements.ImportOptions{SkipValidation: true}, nil)
	if err != nil || checked.Issues == nil {
		t.Errorf("skip-validation checked = %+v %v", checked, err)
	}

	if got := entriesOf(settlements.ParsedDocument{}); len(got) != 0 {
		t.Errorf("entriesOf empty = %+v", got)
	}
	utility := settlements.DocumentUtility
	doc := settlements.ParsedDocument{Type: &utility, UtilityRecords: []settlements.ParsedUtilityRecord{{ApartmentExternalID: "a1"}}}
	if got := entriesOf(doc); len(got) != 1 || got[0].Utility == nil {
		t.Errorf("entriesOf utility = %+v", got)
	}
	annual := settlements.DocumentAnnual
	doc = settlements.ParsedDocument{Type: &annual, AnnualRecords: []settlements.ParsedAnnualRecord{{ApartmentLabel: "a1"}}}
	if got := entriesOf(doc); len(got) != 1 || got[0].Annual == nil {
		t.Errorf("entriesOf annual = %+v", got)
	}
}

func TestCleanImportReplaceFailure(t *testing.T) {
	ctx := context.Background()
	imp := utilityImporter()
	imp.replaceErr = errImporterBoom
	s := utilityService(imp)
	options := settlements.StandardImport
	options.CleanImport = true
	r := s.ImportSettlements(ctx, []settlements.Upload{anaUpload("media.pdf")}, nil, options, time.Now())
	if !r.OK {
		t.Fatalf("clean import result = %+v, want a rejected-run response", r)
	}
	if r.Data.Success {
		t.Fatalf("success = %+v, want failure", r.Data)
	}
	if len(r.Data.Files) != 1 || len(r.Data.Files[0].Errors) == 0 {
		t.Fatalf("files = %+v, want the clean-import failure issue", r.Data.Files)
	}
	if got := r.Data.Files[0].Errors[0].Message; got != cleanSaveFailed {
		t.Errorf("issue = %q, want %q", got, cleanSaveFailed)
	}
}
