package usecase

import (
	"context"
	"strconv"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
)

func issueContext(fileName string, matched *settlements.MatchedRecord) validate.IssueContext {
	var external *string
	if matched.Apartment != nil {
		external = settlements.StringPtr(matched.Apartment.ExternalApartmentID)
	}
	return validate.IssueContext{
		FileName: fileName, ApartmentExternalID: external,
		Subject: validate.RecordSubject(matched.ApartmentLabel, matched.Header()),
	}
}

func checkContent(matched *settlements.MatchedRecord, c validate.IssueContext) []settlements.Issue {
	if matched.Type == settlements.DocumentUtility {
		return append(validate.CheckUtilityConsistency(matched.Utility, c),
			validate.CheckUtilityWarnings(matched.Utility, c)...)
	}
	return validate.CheckAnnualRecord(matched.Annual, c)
}

// compareWithStored reports the status of a record against the stored one of
// the same apartment and period: new, unchanged (the same content, ignoring
// the issue date and file name) or changed.
func (s *Service) compareWithStored(ctx context.Context, matched *settlements.MatchedRecord) (settlements.RecordStatus, error) {
	header := matched.Header()
	period := settlements.StoredPeriod{PeriodFrom: header.PeriodFrom, PeriodTo: header.PeriodTo}
	if matched.Type == settlements.DocumentUtility {
		stored, err := s.Importer.StoredUtilityContent(ctx, matched.Apartment.ID, period)
		if err != nil || stored == nil {
			return settlements.StatusNew, err
		}
		if settlements.CanonicalUtilityContent(*stored) == settlements.CanonicalContent(matched.SettlementRecord) {
			return settlements.StatusUnchanged, nil
		}
		return settlements.StatusChanged, nil
	}
	stored, err := s.Importer.StoredAnnualContent(ctx, matched.Apartment.ID, period)
	if err != nil || stored == nil {
		return settlements.StatusNew, err
	}
	if settlements.CanonicalAnnualContent(*stored) == settlements.CanonicalContent(matched.SettlementRecord) {
		return settlements.StatusUnchanged, nil
	}
	return settlements.StatusChanged, nil
}

func (s *Service) checkRecord(ctx context.Context, matched *settlements.MatchedRecord, fileName string, options settlements.ImportOptions, replaced []settlements.ReplacedPeriods) (settlements.CheckedRecord, error) {
	c := issueContext(fileName, matched)
	found := append([]settlements.Issue{}, matched.Issues...)
	found = append(found, checkContent(matched, c)...)
	if matched.Apartment != nil {
		against, err := s.checkAgainstData(ctx, matched, c, replaced)
		if err != nil {
			return settlements.CheckedRecord{}, err
		}
		found = append(found, against...)
	}
	issues := found
	if options.SkipValidation {
		issues = settlements.RelaxIssues(found)
	}
	blocked := matched.Apartment == nil || hasError(issues)
	var status settlements.RecordStatus
	switch {
	case blocked:
		status = settlements.StatusBlocked
	case options.CleanImport:
		// A clean import removes what is stored, so every record of it is new.
		status = settlements.StatusNew
	default:
		stored, err := s.compareWithStored(ctx, matched)
		if err != nil {
			return settlements.CheckedRecord{}, err
		}
		status = stored
	}
	confirmations := []settlements.ConfirmationReason{}
	if status == settlements.StatusNew || status == settlements.StatusChanged {
		if matched.Annotated {
			confirmations = append(confirmations, settlements.ConfirmOwnerAnnotation)
		}
		if status == settlements.StatusChanged {
			confirmations = append(confirmations, settlements.ConfirmReplace)
		}
	}
	if issues == nil {
		issues = []settlements.Issue{}
	}
	checked := settlements.CheckedRecord{
		MatchedRecord: *matched, Key: settlements.RecordKey(matched), Status: status,
		Confirmations: confirmations,
	}
	checked.Issues = issues
	return checked, nil
}

func hasError(issues []settlements.Issue) bool {
	for _, issue := range issues {
		if issue.Severity == settlements.SeverityError {
			return true
		}
	}
	return false
}

// checkFile runs every check of a prepared file against the current data.
func (s *Service) checkFile(ctx context.Context, file settlements.PreparedFile, options settlements.ImportOptions, replaced []settlements.ReplacedPeriods) (settlements.CheckedFile, error) {
	records := make([]settlements.CheckedRecord, 0, len(file.Records))
	for _, matched := range file.Records {
		checked, err := s.checkRecord(ctx, matched, file.FileName, options, replaced)
		if err != nil {
			return settlements.CheckedFile{}, err
		}
		records = append(records, checked)
	}
	issues := file.Issues
	if options.SkipValidation {
		issues = settlements.RelaxIssues(issues)
	}
	if issues == nil {
		issues = []settlements.Issue{}
	}
	return settlements.CheckedFile{
		FileName: file.FileName, DocumentType: file.DocumentType, Records: records, Issues: issues,
	}, nil
}

// checkAgainstData compares a matched record with the stored charges and
// settlements, leaving out the settlements a clean import removes.
func (s *Service) checkAgainstData(ctx context.Context, matched *settlements.MatchedRecord, c validate.IssueContext, replaced []settlements.ReplacedPeriods) ([]settlements.Issue, error) {
	apartment := matched.Apartment
	header := matched.Header()
	period := settlements.StoredPeriod{PeriodFrom: header.PeriodFrom, PeriodTo: header.PeriodTo}
	issues := []settlements.Issue{}
	issues = append(issues, validate.CheckOwnerPeriod(*apartment, period, c)...)
	overlapping, err := s.Importer.OverlappingPeriods(ctx, matched.Type, *apartment, period, replaced)
	if err != nil {
		return nil, err
	}
	issues = append(issues, validate.CheckOverlap(overlapping, c)...)
	charges, err := s.recordCharges(ctx, matched, c)
	if err != nil {
		return nil, err
	}
	issues = append(issues, charges...)
	if matched.Type != settlements.DocumentUtility {
		return issues, nil
	}
	history, err := s.Importer.MeterHistory(ctx, matched.Utility.Readings, *apartment, period, replaced)
	if err != nil {
		return nil, err
	}
	issues = append(issues, validate.CheckMeterHistory(matched.Utility.Readings, history, apartment.ExternalApartmentID, c)...)
	return issues, nil
}

func (s *Service) recordCharges(ctx context.Context, matched *settlements.MatchedRecord, c validate.IssueContext) ([]settlements.Issue, error) {
	apartment := matched.Apartment
	header := matched.Header()
	periods := settlements.MonthsBetween(header.PeriodFrom, header.PeriodTo)
	if matched.Type == settlements.DocumentUtility {
		charges, err := s.Importer.ApartmentCharges(ctx, apartment.ID, periods)
		if err != nil {
			return nil, err
		}
		return validate.CheckUtilityCharges(matched.Utility, charges, c), nil
	}
	// The yearly allocation can be booked after a partial period.
	periods = append(periods, settlements.AllocationPeriod(header.PeriodTo))
	charges, err := s.Importer.ApartmentCharges(ctx, apartment.ID, periods)
	if err != nil {
		return nil, err
	}
	// Items of one year share the association's charges.
	community := map[int][]settlements.CommunityCharges{}
	for _, item := range matched.Annual.Items {
		year, err := strconv.Atoi(item.PeriodTo[:4])
		if err != nil {
			return nil, err
		}
		if _, seen := community[year]; !seen {
			totals, err := s.Importer.CommunityCharges(ctx, apartment.HomeownersAssociationID, year)
			if err != nil {
				return nil, err
			}
			community[year] = totals
		}
	}
	issues := []settlements.Issue{}
	for _, item := range matched.Annual.Items {
		year, _ := strconv.Atoi(item.PeriodTo[:4])
		issues = append(issues, validate.CheckAnnualCharges(item, charges, community[year], c)...)
	}
	return issues, nil
}
