package usecase

import (
	"context"
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/pipeline"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

func rejectedRun(reports []settlements.ImportFileDTO, kind settlements.IssueKind, message string) settlements.ImportResponse {
	files := make([]settlements.ImportFileDTO, len(reports))
	for i, report := range reports {
		files[i] = report
		// A file with errors of its own already says why it was not written.
		if len(report.Errors) == 0 {
			files[i].Errors = []settlements.Issue{{
				Kind: kind, Severity: settlements.SeverityError, FileName: report.FileName, Message: message,
			}}
		}
	}
	return settlements.ImportResponse{Success: false, Removed: 0, Files: files}
}

// cleanImport removes the stored settlements of the files' periods and
// writes the files, but only when every one of them can be written.
func (s *Service) cleanImport(ctx context.Context, prepared []settlements.PreparedFile, confirmations []settlements.Confirmation, options settlements.ImportOptions, now time.Time) (pipeline.ImportRun, error) {
	replaced := settlements.ReplacedPeriodsOf(prepared)
	checked := make([]settlements.CheckedFile, 0, len(prepared))
	for _, file := range prepared {
		fileChecked, err := s.checkFile(ctx, file, options, replaced)
		if err != nil {
			return pipeline.ImportRun{}, err
		}
		checked = append(checked, fileChecked)
	}
	reports := make([]settlements.ImportFileDTO, 0, len(checked))
	allWritable := true
	for _, file := range checked {
		report, writable := reviewFile(file, confirmations)
		reports = append(reports, report)
		allWritable = allWritable && writable
	}
	if !allWritable {
		response := rejectedRun(reports, settlements.IssueAborted, cleanAbortedMessage)
		return pipeline.ImportRun{Response: response}, nil
	}
	files := make([]settlementsstore.FileRecords, 0, len(checked))
	for _, file := range checked {
		files = append(files, settlementsstore.FileRecords{FileName: file.FileName, Records: file.Records})
	}
	removedUtility, removedAnnual, err := s.Importer.ReplaceAll(ctx, replaced, files, now)
	if err != nil {
		s.importFailed(ctx, "A clean settlement import failed", err)
		response := rejectedRun(reports, settlements.IssueDatabase, cleanSaveFailed)
		return pipeline.ImportRun{Response: response}, nil
	}
	writes := make([]pipeline.Write, 0, len(checked))
	for i := range reports {
		reports[i].Imported = true
		reports[i].Stats = settlements.ImportStats{Created: len(checked[i].Records)}
		if checked[i].DocumentType != nil {
			writes = append(writes, pipeline.Write{DocumentType: *checked[i].DocumentType, Stats: reports[i].Stats})
		}
	}
	response := settlements.ImportResponse{Success: true, Removed: removedUtility + removedAnnual, Files: reports}
	removed := &pipeline.Removed{Utility: removedUtility, Annual: removedAnnual}
	return pipeline.ImportRun{Response: response, Writes: writes, Removed: removed}, nil
}
