// Package usecase holds the application settings flows.
package usecase

import (
	"context"
	"encoding/json"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// English API messages (English; the SPA translates them).
const (
	InvalidSettingsMessage = "Invalid settings"
	SaveFailedMessage      = "Failed to save settings"
	LoadFailedMessage      = "Failed to load settings"

	moduleSettings = "settings"
)

// Store is the settings store.
type Store interface {
	All(ctx context.Context) (settings.All, error)
	PrivacyPolicy(ctx context.Context) (*string, error)
	Update(ctx context.Context, values settings.Values, now time.Time) (settings.Values, error)
}

// Service runs the settings flows.
type Service struct {
	Settings Store
	Logger   func(module string) *zap.Logger
	Now      func() time.Time
}

func (s *Service) logger(_ context.Context) *zap.Logger {
	if s.Logger == nil {
		return zap.NewNop()
	}
	return s.Logger(moduleSettings)
}

func (s *Service) now() time.Time {
	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	return now().UTC().Truncate(time.Millisecond)
}

// All returns every setting as stored.
func (s *Service) All(ctx context.Context) sharedusecase.Result[settings.All] {
	values, err := s.Settings.All(ctx)
	if err != nil {
		logging.FromContext(ctx, s.logger(ctx)).Error("Settings load error", zap.Error(err))
		return sharedusecase.Failed[settings.All](LoadFailedMessage)
	}
	return sharedusecase.Ok(values)
}

// PrivacyPolicy returns the published policy text, or nil when none is saved.
func (s *Service) PrivacyPolicy(ctx context.Context) sharedusecase.Result[*string] {
	policy, err := s.Settings.PrivacyPolicy(ctx)
	if err != nil {
		logging.FromContext(ctx, s.logger(ctx)).Error("Settings load error", zap.Error(err))
		return sharedusecase.Failed[*string](LoadFailedMessage)
	}
	return sharedusecase.Ok(policy)
}

// Update validates a partial update given as the JSON the browser sent and
// stores it; the result carries the stored values of the updated keys only.
func (s *Service) Update(ctx context.Context, body json.RawMessage) sharedusecase.Result[settings.Values] {
	update := settings.ParseUpdate(body)
	if !update.OK {
		message := update.Message
		if message == "" {
			message = InvalidSettingsMessage
		}
		return sharedusecase.Invalid[settings.Values](message)
	}
	values, err := s.Settings.Update(ctx, update.Values, s.now())
	if err != nil {
		logging.FromContext(ctx, s.logger(ctx)).Error("Settings update error", zap.Error(err))
		return sharedusecase.Failed[settings.Values](SaveFailedMessage)
	}
	return sharedusecase.Ok(values)
}
