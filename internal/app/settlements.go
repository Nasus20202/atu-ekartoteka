package app

import (
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	settlementsapi "github.com/nasus20202/atu-ekartoteka/internal/settlements/httpapi"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// newSettlementsService builds the tenant settlement flows on their stores.
func newSettlementsService(db *database.DB) *usecase.Service {
	return &usecase.Service{
		Users:       userstore.NewUsers(db),
		Settings:    settingsstore.NewSettings(db),
		Apartments:  apartmentsstore.NewApartments(db),
		Settlements: settlementsstore.NewSettlements(db),
		Logger:      logging.New,
	}
}

// registerSettlements adds the tenant settlement routes.
func registerSettlements(r *httpx.Router, db *database.DB) {
	settlementsapi.Register(r, settlementsapi.Deps{Service: newSettlementsService(db)})
}
