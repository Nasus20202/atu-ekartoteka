package app

import (
	adminapi "github.com/nasus20202/atu-ekartoteka/internal/admin/httpapi"
	adminstore "github.com/nasus20202/atu-ekartoteka/internal/admin/store"
	adminusecase "github.com/nasus20202/atu-ekartoteka/internal/admin/usecase"
	apartmentsapi "github.com/nasus20202/atu-ekartoteka/internal/apartments/httpapi"
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	apartmentsusecase "github.com/nasus20202/atu-ekartoteka/internal/apartments/usecase"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

// newAdminApartmentsService builds the admin apartment flows on their stores.
func newAdminApartmentsService(db *database.DB) *apartmentsusecase.Service {
	settlementsService := newSettlementsService(db)
	settlementsService.AdminSettlementsStore = settlementsstore.NewSettlements(db)
	return &apartmentsusecase.Service{
		Apartments:  apartmentsstore.NewApartments(db),
		Charges:     chargesstore.NewCharges(db),
		Payments:    paymentsstore.NewPayments(db),
		Users:       userstore.NewUsers(db),
		Settlements: settlementsService,
		Logger:      logging.New,
	}
}

// newAdminStatsService builds the admin statistics flows on their store.
func newAdminStatsService(db *database.DB) *adminusecase.Service {
	return &adminusecase.Service{
		Store:  adminstore.NewStats(db),
		Logger: logging.New,
	}
}

// registerAdmin adds the admin apartment and statistics routes. The
// association rename and notices routes ride on registerHoa.
func registerAdmin(r *httpx.Router, db *database.DB) {
	apartmentsapi.Register(r, apartmentsapi.Deps{Service: newAdminApartmentsService(db)})
	adminapi.Register(r, adminapi.Deps{Service: newAdminStatsService(db)})
}
