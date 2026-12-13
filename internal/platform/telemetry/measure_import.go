package telemetry

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// MeasureImportRun runs an import and counts it. summarise describes a
// finished run and is called only when the run succeeds. A failed run is
// recorded as a failure and its error returned unchanged. Recording never
// changes the outcome: a panic while summarising or recording is logged
// ("Recording import metrics failed", module import:metrics) and the import
// returns its value as usual.
func MeasureImportRun[T any](
	ctx context.Context,
	m *ImportMetrics,
	logger *zap.Logger,
	importType ImportMetricType,
	run func(context.Context) (T, error),
	summarise func(T) ImportRunSummary,
) (T, error) {
	startedAt := time.Now()
	value, err := run(ctx)
	if err != nil {
		recordSafely(logger, func() {
			m.RecordRun(ctx, importType, ImportFailure, time.Since(startedAt))
		})
		return value, err
	}
	recordSafely(logger, func() {
		m.recordCompletedRun(ctx, importType, summarise(value), time.Since(startedAt))
	})
	return value, nil
}

func recordSafely(logger *zap.Logger, record func()) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err, ok := recovered.(error)
			if !ok {
				err = fmt.Errorf("%v", recovered)
			}
			logger.Error("Recording import metrics failed", zap.Error(err))
		}
	}()
	record()
}
