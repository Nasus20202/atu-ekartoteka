// Package httpapi serves the tenant settlement endpoints.
package httpapi

import (
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements"
	"github.com/nasus20202/atu-ekartoteka/internal/settlements/usecase"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

// Query parameters of the chosen records and the table of readings
// (SETTLEMENT_PARAMS); the view parameter only picks a tab in the browser.
const (
	paramUtility      = "period"
	paramAnnual       = "year"
	paramMeter        = "meter"
	paramReadingSort  = "readingSort"
	paramReadingOrder = "readingOrder"
	apartmentParam    = "apartmentId"
)

const (
	forbiddenMessage = "Forbidden"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// Register adds the tenant settlement endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.User, "/api/settlements/default-apartment", h.defaultApartment)
	r.Get(httpx.User, "/api/settlements/apartments/:apartmentId", h.apartmentSettlements)
	registerSchemas(r)
}

func writeResult[T any](w http.ResponseWriter, result sharedusecase.Result[T]) {
	if result.Code == usecase.CodeForbidden {
		httpx.WriteErrorCode(w, http.StatusForbidden, forbiddenMessage, httpx.CodeForbidden)
		return
	}
	httpx.WriteResult(w, result)
}

// readParam reads one non-empty value of a query parameter; a repeated
// parameter counts as not given.
func readParam(values url.Values, name string) *string {
	list := values[name]
	if len(list) != 1 || list[0] == "" {
		return nil
	}
	return &list[0]
}

// readSelection reads the selection of the settlement views from the query.
func readSelection(values url.Values) settlements.Selection {
	return settlements.Selection{
		UtilityID: readParam(values, paramUtility),
		AnnualID:  readParam(values, paramAnnual),
		Readings: settlements.ToReadingsQuery(
			readParam(values, paramMeter),
			readParam(values, paramReadingSort),
			readParam(values, paramReadingOrder),
		),
	}
}

func (h *handlers) defaultApartment(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.DefaultApartment(c.Request.Context(), identity.UserID))
}

func (h *handlers) apartmentSettlements(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.ApartmentSettlements(
		c.Request.Context(), identity.UserID, c.Param(apartmentParam),
		readSelection(c.Request.URL.Query()), clock.Now(c.Request.Context()),
	))
}
