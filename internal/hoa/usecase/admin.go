package usecase

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Messages of the results (English; the SPA translates them).
const (
	missingFieldsMessage = "Missing required fields"
	renameFailedMessage  = "Failed to save the association name"
	noticesFailedMessage = "Failed to load association headers and footers"
)

const moduleHoa = "hoa"

var errAssociationMissing = errors.New("association not found")

// Notices returns every association with its notice header and footer.
func (s *Service) Notices(ctx context.Context) sharedusecase.Result[[]hoa.NoticeDto] {
	sources, err := s.Hoas.Notices(ctx)
	if err != nil {
		return failed[[]hoa.NoticeDto](ctx, s.Logger, noticesFailedMessage, err)
	}
	list := make([]hoa.NoticeDto, len(sources))
	for i, source := range sources {
		list[i] = hoa.ToNoticeDto(source)
	}
	return sharedusecase.Ok(list)
}

// Rename changes the name of an association.
func (s *Service) Rename(ctx context.Context, id, name string) sharedusecase.Result[hoa.RenameDto] {
	if id == "" || name == "" {
		return sharedusecase.Invalid[hoa.RenameDto](missingFieldsMessage)
	}
	renamed, err := s.Hoas.Rename(ctx, id, name)
	if err != nil {
		return failed[hoa.RenameDto](ctx, s.Logger, renameFailedMessage, err)
	}
	if renamed == nil {
		return failed[hoa.RenameDto](ctx, s.Logger, renameFailedMessage, errAssociationMissing)
	}
	return sharedusecase.Ok(hoa.RenameDto{ID: renamed.ID, Name: renamed.Name})
}

func failed[T any](ctx context.Context, newLogger func(string) *zap.Logger, message string, err error) sharedusecase.Result[T] {
	if newLogger != nil {
		logging.FromContext(ctx, newLogger(moduleHoa)).Error(message, zap.Error(err))
	}
	return sharedusecase.Failed[T](message)
}
