// Package usecase holds the admin statistics flows.
package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Messages of the results (English; the SPA translates them).
const (
	failedMessage = "Failed to load statistics"
)

const moduleAdmin = "admin"

// Stats is the statistics store.
type Stats interface {
	DashboardStats(ctx context.Context) (admin.DatabaseStatsDto, error)
	AssociationStatsSource(ctx context.Context) (admin.AssociationStatsSource, error)
}

// Service runs the admin statistics flows.
type Service struct {
	Store  Stats
	Logger func(module string) *zap.Logger
}

func failed[T any](ctx context.Context, s *Service, err error) sharedusecase.Result[T] {
	if s.Logger != nil {
		logging.FromContext(ctx, s.Logger(moduleAdmin)).Error(failedMessage, zap.Error(err))
	}
	return sharedusecase.Failed[T](failedMessage)
}

// Stats returns the database statistics, with the per-association totals
// when asked for.
func (s *Service) Stats(ctx context.Context, withAssociations bool) sharedusecase.Result[admin.StatsDto] {
	summary, err := s.Store.DashboardStats(ctx)
	if err != nil {
		return failed[admin.StatsDto](ctx, s, err)
	}
	result := admin.StatsDto{DatabaseStatsDto: summary}
	if !withAssociations {
		return sharedusecase.Ok(result)
	}
	source, err := s.Store.AssociationStatsSource(ctx)
	if err != nil {
		return failed[admin.StatsDto](ctx, s, err)
	}
	rows := admin.BuildAssociationStatsRows(source)
	result.Associations = &rows
	return sharedusecase.Ok(result)
}
