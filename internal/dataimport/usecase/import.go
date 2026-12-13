package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/dataimport"
	"github.com/nasus20202/atu-ekartoteka/internal/dataimport/pipeline"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Import runs the batch import of the uploaded files: files are grouped by
// HOA and each HOA is parsed, validated and written in one transaction. The
// run is counted by the data import metrics.
func (s *Service) Import(ctx context.Context, files []dataimport.File, options dataimport.ImportOptions) sharedusecase.Result[dataimport.BatchImportResult] {
	if options.Now == nil {
		now := time.Now()
		options.Now = &now
	}
	batch, _ := measured(ctx, s, telemetry.ImportTypeData,
		func(ctx context.Context) (dataimport.BatchImportResult, error) {
			return s.runBatchImport(ctx, files, options), nil
		},
		func(batch dataimport.BatchImportResult) telemetry.ImportRunSummary {
			return toTelemetrySummary(pipeline.DataImportSummary(batch))
		})
	return sharedusecase.Ok(batch)
}

func (s *Service) runBatchImport(ctx context.Context, files []dataimport.File, options dataimport.ImportOptions) dataimport.BatchImportResult {
	fileErrors := []dataimport.ImportError{}
	groups := dataimport.GroupFilesByHOA(files, &fileErrors)
	results := dataimport.MapWithConcurrency(groups, dataimport.ImportHOAConcurrency,
		func(group dataimport.HOAFiles, _ int) *dataimport.HOAImportResult {
			return s.importSingleHOA(ctx, group.HoaID, group.Group, options, true)
		})
	return batchOf(results, fileErrors)
}

// ValidateFiles runs the parse and file checks over uploaded files without
// writing anything.
func (s *Service) ValidateFiles(ctx context.Context, files []dataimport.File, options dataimport.ImportOptions) sharedusecase.Result[dataimport.BatchImportResult] {
	fileErrors := []dataimport.ImportError{}
	groups := dataimport.GroupFilesByHOA(files, &fileErrors)
	results := dataimport.MapWithConcurrency(groups, dataimport.ImportHOAConcurrency,
		func(group dataimport.HOAFiles, _ int) *dataimport.HOAImportResult {
			return s.importSingleHOA(ctx, group.HoaID, group.Group, options, false)
		})
	return sharedusecase.Ok(batchOf(results, fileErrors))
}

// batchOf copies the file failures into the batch errors and computes the
// success flag.
func batchOf(results []*dataimport.HOAImportResult, fileErrors []dataimport.ImportError) dataimport.BatchImportResult {
	errors := append([]dataimport.ImportError{}, fileErrors...)
	failed := 0
	for _, result := range results {
		if len(result.Errors) == 0 {
			continue
		}
		failed++
		// A held back removal is reported on its own card, not as a file error
		if result.Apartments.Total == 0 && result.PendingChargeRemoval == nil {
			for _, item := range result.Errors {
				copied := dataimport.ImportError{Kind: item.Kind, Message: item.Message, Year: item.Year, HoaID: &result.HoaID}
				errors = append(errors, copied)
			}
		}
	}
	if results == nil {
		results = []*dataimport.HOAImportResult{}
	}
	return dataimport.BatchImportResult{Success: len(errors) == 0 && failed == 0, Results: results, Errors: errors}
}

func (s *Service) importSingleHOA(ctx context.Context, hoaID string, group *dataimport.ImportFileGroup, options dataimport.ImportOptions, write bool) *dataimport.HOAImportResult {
	result := dataimport.NewHOAImportResult(hoaID)
	if group.LokFiles == nil && group.ChargesFiles == nil && group.NotificationsFiles == nil && group.PaymentsFiles == nil {
		result.Errors = append(result.Errors, dataimport.ImportErrorItem{
			Kind:    dataimport.ErrorMissingFiles,
			Message: fmt.Sprintf("Brak plików do importu dla wspólnoty %s.", hoaID),
		})
		return result
	}
	logger := s.logger()
	parsed, err := pipeline.ParseHOAFiles(*group, result, logger)
	if err != nil {
		result.Errors = append(result.Errors, transactionError(err))
		return result
	}
	if !pipeline.ValidateHOAFiles(parsed, result, options) {
		return result
	}
	if !write {
		return result
	}
	err = s.Runner.InTx(ctx, func(txCtx context.Context, q database.Querier) error {
		return s.importHOA(txCtx, q, hoaID, parsed, result, options)
	}, database.WithTimeout(importTransactionTimeout))
	if err != nil {
		var unconfirmed *pipeline.ChargeRemovalUnconfirmedError
		if errors.As(err, &unconfirmed) {
			pipeline.HoldBackChargeRemoval(logger, hoaID, result, unconfirmed.Removal)
			return result
		}
		logging.FromContext(ctx, logger).Error("Import rolled back for HOA, nothing was saved", zap.String("hoaId", hoaID), zap.Error(err))
		result.Errors = append(result.Errors, transactionError(err))
	}
	return result
}

func transactionError(err error) dataimport.ImportErrorItem {
	return dataimport.ImportErrorItem{
		Kind:    dataimport.ErrorTransaction,
		Message: "Błąd transakcji: " + err.Error(),
	}
}
