package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/users"
	"github.com/nasus20202/atu-ekartoteka/internal/users/usecase"
)

type createUserRequest struct {
	Email    string  `json:"email" validate:"required" description:"The e-mail address of the new account." example:"anna@example.com" required:"true"`
	Password string  `json:"password" validate:"required" description:"The initial password; the account must change it at first sign-in when mustChangePassword applies." example:"SekretneHaslo1!" required:"true"`
	Name     *string `json:"name,omitempty" description:"The display name of the new account, the full name shown to users in the app." example:"Anna Kowalska"`
	Role     *string `json:"role,omitempty" description:"ADMIN or TENANT; defaults to TENANT." example:"TENANT" enum:"ADMIN,TENANT"`
	Status   *string `json:"status,omitempty" description:"PENDING, APPROVED or REJECTED; defaults to PENDING." example:"APPROVED" enum:"PENDING,APPROVED,REJECTED"`
}

type statusUpdateRequest struct {
	UserID       string   `json:"userId" validate:"required" description:"The account to update." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Status       string   `json:"status" validate:"required" description:"The new status: PENDING, APPROVED or REJECTED." example:"APPROVED" enum:"PENDING,APPROVED,REJECTED" required:"true"`
	ApartmentIDs []string `json:"apartmentIds,omitempty" description:"Apartments assigned to the account when approving."`
}

type bulkIDsRequest struct {
	ApartmentIDs []string `json:"apartmentIds" validate:"required" description:"The unassigned apartments of the batch." required:"true"`
}

type usersListQuery struct {
	Role   *string `query:"role" json:"role,omitempty" description:"Only accounts with this role: ADMIN or TENANT." example:"TENANT" enum:"ADMIN,TENANT"`
	Status *string `query:"status" json:"status,omitempty" description:"Only accounts in this status: PENDING, APPROVED or REJECTED." example:"PENDING" enum:"PENDING,APPROVED,REJECTED"`
	Page   *int64  `query:"page" json:"page,omitempty" description:"The page, starting at 1." example:"1"`
	Limit  *int64  `query:"limit" json:"limit,omitempty" description:"Rows per page." example:"50"`
	Search *string `query:"search" json:"search,omitempty" description:"Free-text search over e-mail and name." example:"anna"`
	Sort   *string `query:"sort" json:"sort,omitempty" description:"Sort column." example:"Lipowa 5/1"`
	Order  *string `query:"order" json:"order,omitempty" description:"Sort direction: asc or desc." example:"Lipowa 5/1"`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/admin/users", httpx.RouteSchema{
		OperationID: "listUsers", Summary: "List user accounts",
		Description: "Requires a signed-in administrator account. One page of accounts with role/status filters, search and sorting query parameters; answers the page with pagination fields.",
		Response:    usecase.ListPage{}, Query: usersListQuery{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/users", httpx.RouteSchema{
		OperationID: "createUser", Summary: "Create a user account",
		Description: "Requires a signed-in administrator account. Creates one account; the e-mail must be free (case-insensitive) and the password rules apply. New accounts must change their password at first sign-in unless approved with apartments by the bulk flows.",
		Request:     createUserRequest{}, Response: usecase.CreatedUser{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPatch, "/api/admin/users", httpx.RouteSchema{
		OperationID: "updateUserStatus", Summary: "Change an account's status",
		Description: "Requires a signed-in administrator account. Sets the account status; approving may assign the given apartments (they must be unassigned and belong to one association).",
		Request:     statusUpdateRequest{}, Response: usecase.StatusResult{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeNotFound, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/users/bulk-create", httpx.RouteSchema{
		OperationID: "bulkCreateUsers", Summary: "Create accounts for unassigned apartments in bulk",
		Description: "Requires a signed-in administrator account. For the given unassigned apartments, creates one approved account per distinct owner e-mail, assigns the apartments and e-mails each new account a password-setup invitation. Answers counts of created, skipped, errored and e-mail-failed entries; per-apartment failures do not fail the batch.",
		Request:     bulkIDsRequest{}, Response: usecase.BulkCreateSummary{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodPost, "/api/admin/users/bulk-assign", httpx.RouteSchema{
		OperationID: "bulkAssignApartments", Summary: "Assign unassigned apartments to existing accounts",
		Description: "Requires a signed-in administrator account. Assigns the given unassigned apartments to the existing accounts at their e-mail addresses. Answers assigned/skipped/error counts; per-apartment failures do not fail the batch.",
		Request:     bulkIDsRequest{}, Response: usecase.BulkAssignSummary{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeFailed},
	})
	_ = users.Dto{}
}
