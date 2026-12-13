package usecase

import (
	"context"
	"time"

	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// AdminList lists the votings narrowed and ordered as asked, with the
// number of votings in each status.
func (s *Service) AdminList(ctx context.Context, query voting.ListQuery) sharedusecase.Result[voting.AdminListDto] {
	sources, err := s.Votings.ListAdminVotings(ctx, query)
	if err != nil {
		return failed[voting.AdminListDto](ctx, s, err, msgFailed)
	}
	counts, err := s.Votings.CountVotingsByStatus(ctx)
	if err != nil {
		return failed[voting.AdminListDto](ctx, s, err, msgFailed)
	}
	list := make([]voting.ListItemDto, len(sources))
	for i, source := range sources {
		list[i] = voting.ToListItemDto(source)
	}
	return sharedusecase.Ok(voting.AdminListDto{Votings: list, CountsByStatus: counts})
}

// CreateVoting validates an admin's voting input and creates a draft.
func (s *Service) CreateVoting(ctx context.Context, request voting.InputRequest, now time.Time) sharedusecase.Result[voting.IDResult] {
	parsed := voting.ValidateInput(request)
	if parsed.Failed {
		return invalid[voting.IDResult](parsed.Message)
	}
	exists, err := s.Votings.HoaExists(ctx, parsed.Value.HoaID)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	if !exists {
		return invalid[voting.IDResult](msgUnknownHOA)
	}
	id, err := s.Votings.CreateVoting(ctx, parsed.Value, now)
	if err != nil {
		return failed[voting.IDResult](ctx, s, err, msgFailed)
	}
	s.recordStatusChange(ctx, string(voting.StatusDraft))
	return sharedusecase.Ok(voting.IDResult{ID: id})
}
