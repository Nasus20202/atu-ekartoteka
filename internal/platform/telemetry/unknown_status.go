package telemetry

import (
	"context"
	"sync"

	"go.uber.org/zap"
)

// unknownStatusLabel is the `status` of a change recorded with a status the
// recorder does not know, so the point stays visible instead of losing its
// attribute.
const unknownStatusLabel = "unknown"

// unknownStatuses warns once per metric and unknown value.
type unknownStatuses struct {
	logger *zap.Logger
	warned sync.Map
}

func newUnknownStatuses(logger *zap.Logger) *unknownStatuses {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &unknownStatuses{logger: logger}
}

// label returns the label of status, or "unknown" after warning once.
func (u *unknownStatuses) label(_ context.Context, metricName string, labels map[string]string, status string) string {
	if label, ok := labels[status]; ok {
		return label
	}
	if _, seen := u.warned.LoadOrStore(metricName+"\x00"+status, true); !seen {
		u.logger.Warn("Unknown status recorded as unknown", zap.String("metric", metricName), zap.String("status", status))
	}
	return unknownStatusLabel
}
