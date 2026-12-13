// Package httpapi serves the admin statistics endpoint.
package httpapi

import (
	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/admin/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// Register adds the admin statistics endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.Admin, "/api/admin/stats", h.stats)
	registerSchemas(r)
}

func (h *handlers) stats(c *gin.Context) {
	withAssociations := c.Query(admin.AssociationsQueryParam) == admin.AssociationsQueryValue
	httpx.WriteResult(c.Writer, h.Service.Stats(c.Request.Context(), withAssociations))
}
