// Package httpapi serves the homeowners association endpoints.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/hoa/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// hoasDto is the admin association list answer.
type hoasDto struct {
	_                      struct{}          `description:"List of homeowners' associations for administration, ordered by name."`
	HomeownersAssociations []hoa.ListItemDto `json:"homeownersAssociations" description:"Homeowners' associations listed for the caller or the admin, ordered by name." required:"true"`
}

// Register adds the association endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.Admin, "/api/admin/hoa", h.list)
	r.Patch(httpx.Admin, "/api/admin/hoa", h.rename)
	r.Get(httpx.Admin.Attempt(noticesAttempt), "/api/admin/hoa/notices", h.notices)
	registerSchemas(r)
}

func (h *handlers) list(c *gin.Context) {
	list, err := h.Service.List(c.Request.Context(), c.Query("search"))
	if err != nil {
		panic(err) // reported by the recovery middleware as a failed request
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, hoasDto{HomeownersAssociations: list})
}
