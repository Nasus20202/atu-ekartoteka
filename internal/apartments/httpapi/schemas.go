package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/apartments"
	"github.com/nasus20202/atu-ekartoteka/internal/apartments/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type apartmentsListQuery struct {
	Page         *int64  `query:"page" json:"page,omitempty" description:"The page, starting at 1; invalid values fall back to 1." example:"1"`
	Limit        *int64  `query:"limit" json:"limit,omitempty" description:"Rows per page; invalid values fall back to 20." example:"20"`
	HoaID        *string `query:"hoaId" json:"hoaId,omitempty" description:"Only apartments of this association." example:"cmiqi2top0006x0ko1234abcd"`
	Search       *string `query:"search" json:"search,omitempty" description:"Free-text search over address, owner and external ids." example:"Lipowa"`
	ActiveOnly   *string `query:"activeOnly" json:"activeOnly,omitempty" description:"true shows only active apartments." example:"true"`
	AssignableTo *string `query:"assignableTo" json:"assignableTo,omitempty" description:"Only apartments assignable to this user id." example:"cmiqi2top0006x0ko1234abcd"`
	Sort         *string `query:"sort" json:"sort,omitempty" description:"Sort column: label, owner or share." example:"label"`
	Order        *string `query:"order" json:"order,omitempty" description:"Sort direction: asc or desc." example:"asc"`
}

type apartmentDetailQuery struct {
	UtilityPeriod *string `query:"period" json:"period,omitempty" description:"The utility settlement period (YYYYMM) to show." example:"202501"`
	AnnualYear    *string `query:"year" json:"year,omitempty" description:"The annual settlement year to show." example:"2025"`
	Meter         *string `query:"meter" json:"meter,omitempty" description:"The meter device to filter readings by." example:"Wodomierz główny"`
	ReadingSort   *string `query:"readingSort" json:"readingSort,omitempty" description:"Reading sort key." example:"Lipowa 5/1"`
	ReadingOrder  *string `query:"readingOrder" json:"readingOrder,omitempty" description:"Reading sort direction: asc or desc." example:"Lipowa 5/1"`
}

type unassignedQuery struct {
	Page  *int64  `query:"page" json:"page,omitempty" description:"The page, starting at 1." example:"1"`
	Limit *int64  `query:"limit" json:"limit,omitempty" description:"Rows per page, at most 100." example:"10"`
	Mode  *string `query:"mode" json:"mode,omitempty" description:"assignable shows only apartments that can be assigned." example:"assignable"`
}

// Path parameters of the administration apartment operations.
type hoaApartmentPath struct {
	HoaID       string `path:"hoaId" description:"The association id (part of the address; the apartment is read by its own id)." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
	ApartmentID string `path:"apartmentId" description:"The apartment id." format:"cuid2" example:"cmiqi2top0006x0ko1234abcd"`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/admin/apartments", httpx.RouteSchema{
		OperationID: "listAdminApartments", Summary: "List apartments for administration",
		Description: "Requires a signed-in administrator account. One page of all apartments with filtering, search and sorting query parameters; answers the page with pagination fields.",
		Response:    apartments.PageDto{}, Query: apartmentsListQuery{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/apartments/:hoaId/:apartmentId", httpx.RouteSchema{
		OperationID: "getAdminApartment", Summary: "Read one apartment for administration",
		Description: "Requires a signed-in administrator account. The apartment with its association, assignee, charges, payments and the selected settlement views (utility by period, annual by year, meter readings).",
		Response:    usecase.DetailResponse{}, Query: apartmentDetailQuery{},
		Params:     hoaApartmentPath{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPatch, "/api/admin/apartments", httpx.RouteSchema{
		OperationID: "setApartmentActive", Summary: "Activate or deactivate an apartment",
		Description: "Requires a signed-in administrator account. Sets the active flag of one apartment; isActive must be present as a boolean.",
		Request:     setActiveRequest{}, Response: apartments.SetActiveDto{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/unassigned-apartments", httpx.RouteSchema{
		OperationID: "listUnassignedApartments", Summary: "List apartments without an assignee",
		Description: "Requires a signed-in administrator account. One page of apartments not assigned to any account, optionally only those assignable (mode=assignable).",
		Response:    apartments.UnassignedPageDto{}, Query: unassignedQuery{},
		ErrorCodes: []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
}
