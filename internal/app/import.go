package app

import (
	apartmentsstore "github.com/nasus20202/atu-ekartoteka/internal/apartments/store"
	chargesstore "github.com/nasus20202/atu-ekartoteka/internal/charges/store"
	importapi "github.com/nasus20202/atu-ekartoteka/internal/dataimport/httpapi"
	importusecase "github.com/nasus20202/atu-ekartoteka/internal/dataimport/usecase"
	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	paymentsstore "github.com/nasus20202/atu-ekartoteka/internal/payments/store"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// registerImport adds the legacy data import routes.
//
// Referenced here until buildParts wires it in seams.go.

func registerImport(r *httpx.Router, db *database.DB, shared Shared) {
	charges := chargesstore.NewCharges(db)
	service := &importusecase.Service{
		Runner:        db,
		Reads:         db.Writer(),
		Hoas:          hoastore.NewHoas(db),
		Apartments:    apartmentsstore.NewApartments(db),
		Charges:       charges,
		Notifications: charges,
		Payments:      paymentsstore.NewPayments(db),
		Metrics:       shared.Metrics.Import,
		Logger:        logging.New,
	}
	importapi.Register(r, importapi.Deps{Service: service, Logger: logging.New})
}
