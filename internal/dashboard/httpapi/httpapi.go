// Package httpapi serves the tenant dashboard, charges and payments endpoints.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/dashboard/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const (
	forbiddenMessage  = "Forbidden"
	apartmentParam    = "apartmentId"
	yearParam         = "year"
	paymentsPathParam = "/api/payments/apartments/:apartmentId/:year"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// Register adds the tenant endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.User, "/api/dashboard/context", h.context)
	r.Get(httpx.User, "/api/dashboard/user", h.dashboardUser)
	r.Get(httpx.User, "/api/dashboard/charge-totals", h.chargeTotals)
	r.Get(httpx.User, "/api/dashboard/monthly-charges", h.monthlyCharges)
	// /api/dashboard/votings is registered by the voting domain.
	r.Get(httpx.User, "/api/charges/overview", h.chargesOverview)
	r.Get(httpx.User, "/api/charges/apartments/:apartmentId", h.apartmentCharges)
	r.Get(httpx.User, "/api/payments/overview", h.paymentsOverview)
	r.Get(httpx.User, paymentsPathParam, h.paymentDetails)
	registerSchemas(r)
}

func writeResult[T any](w http.ResponseWriter, result sharedusecase.Result[T]) {
	if result.Code == usecase.CodeForbidden {
		httpx.WriteErrorCode(w, http.StatusForbidden, forbiddenMessage, httpx.CodeForbidden)
		return
	}
	httpx.WriteResult(w, result)
}

func (h *handlers) context(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.Context(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) dashboardUser(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.DashboardUser(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) chargeTotals(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.ChargeTotals(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) monthlyCharges(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.MonthlyCharges(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) chargesOverview(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.ChargesOverview(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) apartmentCharges(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.ApartmentCharges(
		c.Request.Context(), identity.UserID, c.Param(apartmentParam), clock.Now(c.Request.Context()),
	))
}

func (h *handlers) paymentsOverview(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.PaymentsOverview(c.Request.Context(), identity.UserID, clock.Now(c.Request.Context())))
}

func (h *handlers) paymentDetails(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	writeResult(c.Writer, h.Service.PaymentDetails(
		c.Request.Context(), identity.UserID, c.Param(apartmentParam), c.Param(yearParam), clock.Now(c.Request.Context()),
	))
}
