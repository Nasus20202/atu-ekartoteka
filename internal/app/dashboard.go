package app

import (
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	"github.com/nasus20202/atu-ekartoteka/internal/dashboard/usecase"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settingsstore "github.com/nasus20202/atu-ekartoteka/internal/settings/store"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// newDashboardService builds the tenant dashboard flows on their stores.
func newDashboardService(db *database.DB) *usecase.Service {
	return &usecase.Service{
		Users:      userstore.NewUsers(db),
		Settings:   settingsstore.NewSettings(db),
		Apartments: apartmentsstore.NewApartments(db),
		Charges:    chargesstore.NewCharges(db),
		Payments:   paymentsstore.NewPayments(db),
		Logger:     logging.New,
	}
}
