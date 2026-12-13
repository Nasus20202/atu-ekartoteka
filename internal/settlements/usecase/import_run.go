package usecase

import (
	"context"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/pipeline"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/validate"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// PreviewSettlements reports what an import of the files would do, without
// writing anything. The run is counted by the settlement preview metrics.
func (s *Service) PreviewSettlements(ctx context.Context, uploads []settlements.Upload, options settlements.ImportOptions) sharedusecase.Result[settlements.PreviewResponse] {
	response, err := s.measured(ctx, telemetry.ImportTypeSettlementPreview,
		func(ctx context.Context) (settlements.PreviewResponse, error) {
			return s.preview(ctx, uploads, options)
		},
		func(response settlements.PreviewResponse) telemetry.ImportRunSummary {
			return toTelemetrySummary(pipeline.PreviewSummary(response))
		})
	if err != nil {
		s.importFailed(ctx, previewFailedMessage, err)
		return sharedusecase.Failed[settlements.PreviewResponse](previewFailedMessage)
	}
	return sharedusecase.Ok(response)
}

func (s *Service) preview(ctx context.Context, uploads []settlements.Upload, options settlements.ImportOptions) (settlements.PreviewResponse, error) {
	prepared, err := s.prepareFiles(ctx, uploads)
	if err != nil {
		return settlements.PreviewResponse{}, err
	}
	var replaced []settlements.ReplacedPeriods
	if options.CleanImport {
		replaced = settlements.ReplacedPeriodsOf(prepared)
	}
	// Preview checks only read, so files are checked by the same bounded
	// pool that prepared them; the import run below stays sequential
	// because each file is checked after the previous one is stored.
	checkedFiles, err := runIndexed(ctx, len(prepared), func(ctx context.Context, i int) (settlements.CheckedFile, error) {
		return s.checkFile(ctx, prepared[i], options, replaced)
	})
	if err != nil {
		return settlements.PreviewResponse{}, err
	}
	files := make([]settlements.PreviewFileDTO, 0, len(checkedFiles))
	for _, checked := range checkedFiles {
		files = append(files, settlements.ToPreviewFile(checked))
	}
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleSettlementImport)).Info("Settlement preview completed", zap.Int("fileCount", len(files)))
	}
	removals := 0
	if options.CleanImport {
		removals, err = s.Importer.CountReplaced(ctx, replaced)
		if err != nil {
			return settlements.PreviewResponse{}, err
		}
	}
	return settlements.PreviewResponse{Files: files, Removals: removals}, nil
}

// ImportSettlements reads and checks the files again and writes each one
// that has no error and has every confirmation it needs. A clean import
// writes all of them or none. The run is counted by the settlement metrics.
func (s *Service) ImportSettlements(ctx context.Context, uploads []settlements.Upload, confirmations []settlements.Confirmation, options settlements.ImportOptions, now time.Time) sharedusecase.Result[settlements.ImportResponse] {
	run, err := s.measured(ctx, telemetry.ImportTypeSettlement,
		func(ctx context.Context) (pipeline.ImportRun, error) {
			return s.runImport(ctx, uploads, confirmations, options, now)
		},
		func(run pipeline.ImportRun) telemetry.ImportRunSummary {
			return toTelemetrySummary(pipeline.ImportSummary(run))
		})
	if err != nil {
		s.importFailed(ctx, importFailedMessage, err)
		return sharedusecase.Failed[settlements.ImportResponse](importFailedMessage)
	}
	return sharedusecase.Ok(run.Response)
}

func (s *Service) runImport(ctx context.Context, uploads []settlements.Upload, confirmations []settlements.Confirmation, options settlements.ImportOptions, now time.Time) (pipeline.ImportRun, error) {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleSettlementImport)).Info("Settlement import started", zap.Int("fileCount", len(uploads)), zap.Bool("cleanImport", options.CleanImport), zap.Bool("skipValidation", options.SkipValidation))
	}
	prepared, err := s.prepareFiles(ctx, uploads)
	if err != nil {
		return pipeline.ImportRun{}, err
	}
	if options.CleanImport {
		return s.cleanImport(ctx, prepared, confirmations, options, now)
	}
	files := make([]settlements.ImportFileDTO, 0, len(prepared))
	writes := []pipeline.Write{}
	// Each file is checked after the previous one is stored.
	for _, file := range prepared {
		checked, err := s.checkFile(ctx, file, options, nil)
		if err != nil {
			return pipeline.ImportRun{}, err
		}
		report := s.importFile(ctx, checked, confirmations, now)
		files = append(files, report)
		if report.Imported && checked.DocumentType != nil {
			writes = append(writes, pipeline.Write{DocumentType: *checked.DocumentType, Stats: report.Stats})
		}
	}
	success := true
	for _, file := range files {
		success = success && file.Imported
	}
	response := settlements.ImportResponse{Success: success, Removed: 0, Files: files}
	return pipeline.ImportRun{Response: response, Writes: writes}, nil
}

func reviewFile(file settlements.CheckedFile, confirmations []settlements.Confirmation) (settlements.ImportFileDTO, bool) {
	errors, warnings := settlements.FileIssues(file)
	errors = append(errors, validate.FindMissingConfirmations(file, confirmations)...)
	report := settlements.ImportFileDTO{
		FileName: file.FileName, Imported: false,
		Stats: settlements.ImportStats{}, Errors: errors, Warnings: warnings,
	}
	return report, len(errors) == 0 && len(file.Records) > 0
}

func (s *Service) importFile(ctx context.Context, file settlements.CheckedFile, confirmations []settlements.Confirmation, now time.Time) settlements.ImportFileDTO {
	report, writable := reviewFile(file, confirmations)
	if !writable {
		return report
	}
	savable := make([]settlements.CheckedRecord, 0, len(file.Records))
	for _, record := range file.Records {
		if record.Status != settlements.StatusUnchanged && record.Apartment != nil {
			savable = append(savable, record)
		}
	}
	if err := s.Importer.SaveFile(ctx, settlementsstore.FileRecords{FileName: file.FileName, Records: savable}, now); err != nil {
		s.importFailed(ctx, "Saving a settlement file failed", err)
		report.Errors = append(report.Errors, settlements.Issue{
			Kind: settlements.IssueDatabase, Severity: settlements.SeverityError,
			FileName: file.FileName, Message: saveFailedMessage,
		})
		return report
	}
	report.Imported = true
	for _, record := range file.Records {
		switch record.Status {
		case settlements.StatusNew:
			report.Stats.Created++
		case settlements.StatusChanged:
			report.Stats.Updated++
		case settlements.StatusUnchanged:
			report.Stats.Unchanged++
		}
	}
	return report
}
