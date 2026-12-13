package app

import (
	hoaapi "github.com/nasus20202/atu-ekartoteka/internal/hoa/httpapi"
	hoastore "github.com/nasus20202/atu-ekartoteka/internal/hoa/store"
	hoausecase "github.com/nasus20202/atu-ekartoteka/internal/hoa/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// registerHoa adds the homeowners association routes.
func registerHoa(r *httpx.Router, db *database.DB) {
	service := &hoausecase.Service{Hoas: hoastore.NewHoas(db)}
	hoaapi.Register(r, hoaapi.Deps{Service: service})
}
