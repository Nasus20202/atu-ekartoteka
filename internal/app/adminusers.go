package app

import (
	"time"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settingsapi "github.com/nasus20202/atu-ekartoteka/internal/settings/httpapi"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	settingsusecase "github.com/nasus20202/atu-ekartoteka/internal/settings/usecase"
	usersapi "github.com/nasus20202/atu-ekartoteka/internal/users/httpapi"
	usersstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
	usersusecase "github.com/nasus20202/atu-ekartoteka/internal/users/usecase"
)

// registerAdminUsers adds the admin user endpoints.
func registerAdminUsers(r *httpx.Router, db *database.DB, shared Shared) {
	service := &usersusecase.Service{
		Users:      usersstore.NewUsers(db),
		Apartments: store.NewApartments(db),
		Mail:       email.NewService(email.ConfigFromEnv(), logging.New("email.service"), email.WithRecorder(shared.Metrics.EmailRecorder())),
		Metrics:    shared.Metrics.Auth,
		Logger:     logging.New,
		Now:        time.Now,
	}
	usersapi.Register(r, usersapi.Deps{Service: service})
}

// registerAdminSettings adds the settings and public privacy policy endpoints.
func registerAdminSettings(r *httpx.Router, db *database.DB) {
	service := &settingsusecase.Service{
		Settings: settingsstore.NewSettings(db),
		Logger:   logging.New,
		Now:      time.Now,
	}
	settingsapi.Register(r, settingsapi.Deps{Service: service})
}
