package parse

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"regexp"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
)

var signatures = []struct {
	documentType settlements.DocumentType
	patterns     []*regexp.Regexp
}{
	{settlements.DocumentUtility, []*regexp.Regexp{regexp.MustCompile(`^Usługa:`), regexp.MustCompile(`^Okres od Okres do Ilość Cena `)}},
	{settlements.DocumentAnnual, []*regexp.Regexp{regexp.MustCompile(`^Tytułem:`), regexp.MustCompile(`^Współczynnik dla lokalu:`)}},
}

// DetectDocumentType decides the type from the content only: titles differ
// between communities and may be missing, and file names are chosen by
// people. It returns nil for neither or both templates.
func DetectDocumentType(rows []Row) *settlements.DocumentType {
	var matching []settlements.DocumentType
	for _, signature := range signatures {
		all := true
		for _, pattern := range signature.patterns {
			found := false
			for _, row := range rows {
				if pattern.MatchString(row.Text) {
					found = true
					break
				}
			}
			all = all && found
		}
		if all {
			matching = append(matching, signature.documentType)
		}
	}
	if len(matching) != 1 {
		return nil
	}
	return &matching[0]
}

// The annual template prints a legend in small text next to its rows and
// large decorative brackets around the coefficient
const (
	annualLegendHeight  = 7.5
	annualBracketHeight = 30
)

// IsAnnualContent keeps the items the annual parser reads.
func IsAnnualContent(item Item) bool {
	return item.Height > annualLegendHeight && item.Height < annualBracketHeight
}

func unknown(problem settlements.ParseProblem) settlements.ParsedDocument {
	return settlements.ParsedDocument{
		UtilityRecords: []settlements.ParsedUtilityRecord{},
		AnnualRecords:  []settlements.ParsedAnnualRecord{},
		OwnerTotals:    []settlements.AnnualOwnerTotal{},
		Problems:       []settlements.ParseProblem{problem},
	}
}

// contextualReader is an optional PageReader capability: reading with a
// context, so a cancelled caller interrupts the parse instead of waiting
// for it. The native reader implements it; test fakes need not.
type contextualReader interface {
	ReadPagesContext(ctx context.Context, data []byte) ([]Page, error)
}

// SettlementPDF reads a settlement printout; problems are reported
// instead of returned as errors.
func SettlementPDF(reader PageReader, data []byte) settlements.ParsedDocument {
	return SettlementPDFContext(context.Background(), reader, data)
}

// SettlementPDFContext is SettlementPDF with the caller's context, forwarded
// to readers that accept one.
func SettlementPDFContext(ctx context.Context, reader PageReader, data []byte) settlements.ParsedDocument {
	var pages []Page
	var err error
	if cr, ok := reader.(contextualReader); ok {
		pages, err = cr.ReadPagesContext(ctx, data)
	} else {
		pages, err = reader.ReadPages(data)
	}
	if err != nil {
		return unknown(settlements.ParseProblem{
			Kind:    settlements.ProblemUnreadable,
			Message: "Nie można odczytać pliku PDF.",
		})
	}

	rows := ToRows(pages, nil)
	documentType := DetectDocumentType(rows)
	if documentType == nil {
		return unknown(settlements.ParseProblem{
			Kind:    settlements.ProblemUnknownDocument,
			Message: "Nierozpoznany dokument: to nie jest rozliczenie mediów ani rozliczenie kosztów rzeczywistych.",
		})
	}
	document := settlements.ParsedDocument{
		Type:           documentType,
		UtilityRecords: []settlements.ParsedUtilityRecord{},
		AnnualRecords:  []settlements.ParsedAnnualRecord{},
		OwnerTotals:    []settlements.AnnualOwnerTotal{},
	}
	if *documentType == settlements.DocumentUtility {
		utility := UtilityRows(rows)
		document.UtilityRecords, document.Problems = utility.Records, utility.Problems
	} else {
		annual := AnnualRows(ToRows(pages, IsAnnualContent))
		document.AnnualRecords, document.OwnerTotals, document.Problems = annual.Records, annual.OwnerTotals, annual.Problems
	}
	return document
}

// MaxFileBytes is far above any printout; it stops a small upload from
// expanding without limit.
const MaxFileBytes = 20 * 1024 * 1024

// ErrUndecodable is returned for an upload that is not gzipped base64.
var ErrUndecodable = errors.New("settlement upload cannot be decoded")

// DecodeUpload returns the file as uploaded: gzipped content in base64.
func DecodeUpload(name, content string) (settlements.Upload, error) {
	compressed, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return settlements.Upload{}, ErrUndecodable
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return settlements.Upload{}, ErrUndecodable
	}
	data, err := io.ReadAll(io.LimitReader(zr, MaxFileBytes+1))
	if err != nil || len(data) > MaxFileBytes {
		return settlements.Upload{}, ErrUndecodable
	}
	return settlements.Upload{FileName: name, Data: data}, nil
}
