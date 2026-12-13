package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type hoaListQuery struct {
	Search *string `query:"search" json:"search,omitempty" description:"Free-text filter over the association name." example:"Lipowa"`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/admin/hoa", httpx.RouteSchema{
		OperationID: "listHoas", Summary: "List homeowners' associations",
		Description: "Requires a signed-in administrator account. Every association with apartment counts and last data dates, optionally filtered by the search query parameter.",
		Response:    hoasDto{}, Query: hoaListQuery{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPatch, "/api/admin/hoa", httpx.RouteSchema{
		OperationID: "renameHoa", Summary: "Rename a homeowners' association",
		Description: "Requires a signed-in administrator account. Renames one association by id; a missing id or name is invalid.",
		Request:     renameRequest{}, Response: hoa.RenameDto{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/hoa/notices", httpx.RouteSchema{
		OperationID: "listHoaNotices", Summary: "List association notices",
		Description: "Requires a signed-in administrator account. Associations that carry a notice for the dashboard, with the notice text.",
		Response:    noticesDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
}
