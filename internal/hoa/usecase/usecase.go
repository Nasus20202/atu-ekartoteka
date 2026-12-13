// Package usecase holds the homeowners association flows.
package usecase

import (
	"context"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
)

// Hoas lists associations, their notices and renames.
type Hoas interface {
	List(ctx context.Context, search string) ([]hoa.ListItemSource, error)
	Notices(ctx context.Context) ([]hoa.HomeownersAssociation, error)
	Rename(ctx context.Context, id, name string) (*hoa.HomeownersAssociation, error)
}

// Service runs the association flows.
type Service struct {
	Hoas   Hoas
	Logger func(module string) *zap.Logger
}

// List returns the associations matching the search text as list DTOs.
func (s *Service) List(ctx context.Context, search string) ([]hoa.ListItemDto, error) {
	sources, err := s.Hoas.List(ctx, search)
	if err != nil {
		return nil, err
	}
	list := make([]hoa.ListItemDto, len(sources))
	for i, source := range sources {
		list[i] = hoa.ToListItemDto(source)
	}
	return list, nil
}
