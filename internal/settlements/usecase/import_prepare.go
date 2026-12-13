package usecase

import (
	"context"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
)

// prepareFiles reads and matches the selected files and compares them with
// each other. Reading a printout is the expensive part and the reader is
// safe for concurrent use, so files are prepared by a bounded worker pool
// (one worker per CPU); the result order matches the upload order, which
// batch-conflict detection depends on.
func (s *Service) prepareFiles(ctx context.Context, uploads []settlements.Upload) ([]settlements.PreparedFile, error) {
	files, err := runIndexed(ctx, len(uploads), func(ctx context.Context, i int) (settlements.PreparedFile, error) {
		return s.prepareFile(ctx, uploads[i])
	})
	if err != nil {
		return nil, err
	}
	return validate.AddBatchConflicts(files), nil
}

func (s *Service) prepareFile(ctx context.Context, upload settlements.Upload) (settlements.PreparedFile, error) {
	document := parse.SettlementPDFContext(ctx, s.Reader, upload.Data)
	records := []*settlements.MatchedRecord{}
	entries := entriesOf(document)
	for _, entry := range entries {
		matched, err := s.matchRecord(ctx, entry, upload.FileName)
		if err != nil {
			return settlements.PreparedFile{}, err
		}
		records = append(records, matched)
	}
	issues := make([]settlements.Issue, 0, len(document.Problems))
	for _, problem := range document.Problems {
		issues = append(issues, settlements.Issue{
			Kind:     settlements.IssueKind(string(problem.Kind)),
			Severity: settlements.SeverityError,
			FileName: upload.FileName,
			Page:     problem.Page,
			Message:  problem.Message,
		})
	}
	if document.Type != nil && *document.Type == settlements.DocumentAnnual {
		issues = append(issues, validate.CheckOwnerTotals(document.OwnerTotals, upload.FileName)...)
	}
	return settlements.PreparedFile{
		FileName: upload.FileName, DocumentType: document.Type, Records: records, Issues: issues,
	}, nil
}

func entriesOf(document settlements.ParsedDocument) []settlements.SettlementRecord {
	entries := []settlements.SettlementRecord{}
	if document.Type == nil {
		return entries
	}
	if *document.Type == settlements.DocumentUtility {
		for i := range document.UtilityRecords {
			entries = append(entries, settlements.SettlementRecord{Type: settlements.DocumentUtility, Utility: &document.UtilityRecords[i]})
		}
		return entries
	}
	for i := range document.AnnualRecords {
		entries = append(entries, settlements.SettlementRecord{Type: settlements.DocumentAnnual, Annual: &document.AnnualRecords[i]})
	}
	return entries
}

// matchRecord finds the apartment record of a printed record, or states why
// it cannot: a utility record by its external apartment ID, an annual record
// by its address, then by the owner name.
func (s *Service) matchRecord(ctx context.Context, entry settlements.SettlementRecord, fileName string) (*settlements.MatchedRecord, error) {
	label, candidates, err := s.candidatesOf(ctx, &entry)
	if err != nil {
		return nil, err
	}
	owners := make([]*string, len(candidates))
	for i := range candidates {
		owners[i] = candidates[i].Owner
	}
	match := settlements.MatchOwner(entry.Header().PrintedOwner, owners)
	matched := &settlements.MatchedRecord{
		SettlementRecord: entry, ApartmentLabel: label,
		Issues: []settlements.Issue{},
	}
	if match.Index >= 0 {
		matched.Apartment = &candidates[match.Index]
		matched.Annotated = match.Status == settlements.OwnerAnnotation
		return matched, nil
	}
	reason := "lokal nie ma takiego właściciela."
	switch {
	case match.Status == settlements.OwnerAmbiguous:
		reason = "pasuje więcej niż jeden lokal."
	case len(candidates) == 0:
		reason = "nie ma takiego lokalu."
	}
	matched.Issues = []settlements.Issue{validate.ErrorIssue(validate.IssueContext{
		FileName: fileName, Subject: validate.RecordSubject(label, entry.Header()),
	}, settlements.IssueMatch, reason)}
	return matched, nil
}

func (s *Service) candidatesOf(ctx context.Context, entry *settlements.SettlementRecord) (string, []settlements.ApartmentCandidate, error) {
	if entry.Type == settlements.DocumentUtility {
		candidates, err := s.Importer.CandidatesByExternalID(ctx, entry.Utility.ApartmentExternalID)
		return entry.Utility.ApartmentExternalID, candidates, err
	}
	candidates, err := s.Importer.CandidatesByAddress(ctx, entry.Annual.Address)
	return entry.Annual.ApartmentLabel, candidates, err
}
