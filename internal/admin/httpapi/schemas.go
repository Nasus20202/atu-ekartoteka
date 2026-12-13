package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/admin"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type statsQuery struct {
	Associations *string `query:"associations" json:"associations,omitempty" description:"true adds the per-association breakdown rows." example:"true"`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/admin/stats", httpx.RouteSchema{
		OperationID: "getAdminStats", Summary: "Read database statistics",
		Description: "Requires a signed-in administrator account. Row counts and last-change dates per entity; with associations=true each entity also breaks down per association (the associations query parameter).",
		Response:    admin.StatsDto{}, Query: statsQuery{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
}
