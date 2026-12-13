package parse_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	t.Parallel()
	cases := map[float64]bool{7.5: false, 7.6: true, 12: true, 29.9: true, 30: false, 0: false}
	for height, want := range cases {
		got := parse.IsAnnualContent(parse.Item{Height: height})
		assert.Equal(t, want, got, "height %v = %v, want %v", height, got, want)
	}
}

func TestSettlementPDFFakeReaders(t *testing.T) {
	t.Parallel()
	// Garbage through the real reader is unreadable, not an error.
	doc := parse.SettlementPDF(pdfreader.New(), []byte("not a pdf"))
	require.Equal(t, 1, len(doc.Problems), "garbage = %+v", doc)
	require.Equal(t, settlements.ProblemUnreadable, doc.Problems[0].Kind, "garbage = %+v", doc)
	assert.NotNil(t, doc.UtilityRecords, "unknown document must carry empty slices: %+v", doc)
	assert.NotNil(t, doc.AnnualRecords, "unknown document must carry empty slices: %+v", doc)
	assert.NotNil(t, doc.OwnerTotals, "unknown document must carry empty slices: %+v", doc)

	// A plain reader with no pages detects no document type.
	doc = parse.SettlementPDF(plainReader{}, []byte("x"))
	require.Equal(t, 1, len(doc.Problems), "empty pages = %+v", doc)
	require.Equal(t, settlements.ProblemUnknownDocument, doc.Problems[0].Kind, "empty pages = %+v", doc)

	// A contextual reader receives the caller's context.
	reader := &contextualFakeReader{}
	doc = parse.SettlementPDFContext(context.Background(), reader, []byte("x"))
	assert.True(t, reader.sawCtx, "contextual reader must see the context")
	require.Equal(t, 1, len(doc.Problems), "contextual empty = %+v", doc)
	require.Equal(t, settlements.ProblemUnknownDocument, doc.Problems[0].Kind, "contextual empty = %+v", doc)

	reader.failCtx = true
	doc = parse.SettlementPDFContext(context.Background(), reader, []byte("x"))
	require.Equal(t, 1, len(doc.Problems), "contextual failure = %+v", doc)
	require.Equal(t, settlements.ProblemUnreadable, doc.Problems[0].Kind, "contextual failure = %+v", doc)
}

func TestSettlementPDFRealFixtures(t *testing.T) {
	t.Parallel()
	utilityBytes, err := os.ReadFile("testdata/printouts/utility-negative-total.pdf")
	require.NoError(t, err)
	doc := parse.SettlementPDF(pdfreader.New(), utilityBytes)
	require.NotNil(t, doc.Type, "utility fixture type = %v problems = %+v", doc.Type, doc.Problems)
	require.Equal(t, settlements.DocumentUtility, *doc.Type, "utility fixture type = %v problems = %+v", doc.Type, doc.Problems)
	assert.NotEqual(t, 0, len(doc.UtilityRecords), "utility fixture must yield records")

	annualBytes, err := os.ReadFile("testdata/printouts/annual-annotated.pdf")
	require.NoError(t, err)
	doc = parse.SettlementPDF(pdfreader.New(), annualBytes)
	require.NotNil(t, doc.Type, "annual fixture type = %v problems = %+v", doc.Type, doc.Problems)
	require.Equal(t, settlements.DocumentAnnual, *doc.Type, "annual fixture type = %v problems = %+v", doc.Type, doc.Problems)
	assert.False(t, len(doc.AnnualRecords) == 0 && len(doc.OwnerTotals) == 0, "annual fixture must yield records or owner totals")
}
