package app

import (
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	settlementsapi "github.com/nasus20202/atu-ekartoteka/internal/settlements/httpapi"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/parse/pdfreader"
	settlementsstore "github.com/nasus20202/atu-ekartoteka/internal/settlements/store"
)

// settlementPages reads settlement PDFs with the pure-Go pdfreader.
var settlementPages = pdfreader.New()

// registerSettlementImport adds the settlement PDF import routes.
func registerSettlementImport(r *httpx.Router, db *database.DB, shared Shared) {
	service := newSettlementsService(db)
	service.Importer = settlementsstore.NewSettlements(db)
	service.Reader = settlementPages
	service.Metrics = shared.Metrics.Import
	settlementsapi.RegisterImport(r, settlementsapi.ImportDeps{Service: service})
}
