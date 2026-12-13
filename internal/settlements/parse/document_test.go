package parse_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse/pdfreader"
)

type plainReader struct{ pages []parse.Page }

func (r plainReader) ReadPages([]byte) ([]parse.Page, error) { return r.pages, nil }

type contextualFakeReader struct {
	pages   []parse.Page
	sawCtx  bool
	failCtx bool
}

func (r *contextualFakeReader) ReadPages([]byte) ([]parse.Page, error) {
	return nil, errors.New("plain path must not be used")
}

func (r *contextualFakeReader) ReadPagesContext(ctx context.Context, _ []byte) ([]parse.Page, error) {
	r.sawCtx = ctx != nil
	if r.failCtx {
		return nil, errors.New("cancelled")
	}
	return r.pages, nil
}

func TestIsAnnualContentBounds(t *testing.T) {
	cases := map[float64]bool{7.5: false, 7.6: true, 12: true, 29.9: true, 30: false, 0: false}
	for height, want := range cases {
		if got := parse.IsAnnualContent(parse.Item{Height: height}); got != want {
			t.Errorf("height %v = %v, want %v", height, got, want)
		}
	}
}

func TestSettlementPDFFakeReaders(t *testing.T) {
	// Garbage through the real reader is unreadable, not an error.
	doc := parse.SettlementPDF(pdfreader.New(), []byte("not a pdf"))
	if len(doc.Problems) != 1 || doc.Problems[0].Kind != settlements.ProblemUnreadable {
		t.Fatalf("garbage = %+v", doc)
	}
	if doc.UtilityRecords == nil || doc.AnnualRecords == nil || doc.OwnerTotals == nil {
		t.Errorf("unknown document must carry empty slices: %+v", doc)
	}

	// A plain reader with no pages detects no document type.
	doc = parse.SettlementPDF(plainReader{}, []byte("x"))
	if len(doc.Problems) != 1 || doc.Problems[0].Kind != settlements.ProblemUnknownDocument {
		t.Fatalf("empty pages = %+v", doc)
	}

	// A contextual reader receives the caller's context.
	reader := &contextualFakeReader{}
	doc = parse.SettlementPDFContext(context.Background(), reader, []byte("x"))
	if !reader.sawCtx {
		t.Error("contextual reader must see the context")
	}
	if len(doc.Problems) != 1 || doc.Problems[0].Kind != settlements.ProblemUnknownDocument {
		t.Fatalf("contextual empty = %+v", doc)
	}

	reader.failCtx = true
	doc = parse.SettlementPDFContext(context.Background(), reader, []byte("x"))
	if len(doc.Problems) != 1 || doc.Problems[0].Kind != settlements.ProblemUnreadable {
		t.Fatalf("contextual failure = %+v", doc)
	}
}

func TestSettlementPDFRealFixtures(t *testing.T) {
	utilityBytes, err := os.ReadFile("testdata/printouts/utility-negative-total.pdf")
	if err != nil {
		t.Fatal(err)
	}
	doc := parse.SettlementPDF(pdfreader.New(), utilityBytes)
	if doc.Type == nil || *doc.Type != settlements.DocumentUtility {
		t.Fatalf("utility fixture type = %v problems = %+v", doc.Type, doc.Problems)
	}
	if len(doc.UtilityRecords) == 0 {
		t.Error("utility fixture must yield records")
	}

	annualBytes, err := os.ReadFile("testdata/printouts/annual-annotated.pdf")
	if err != nil {
		t.Fatal(err)
	}
	doc = parse.SettlementPDF(pdfreader.New(), annualBytes)
	if doc.Type == nil || *doc.Type != settlements.DocumentAnnual {
		t.Fatalf("annual fixture type = %v problems = %+v", doc.Type, doc.Problems)
	}
	if len(doc.AnnualRecords) == 0 && len(doc.OwnerTotals) == 0 {
		t.Error("annual fixture must yield records or owner totals")
	}
}
