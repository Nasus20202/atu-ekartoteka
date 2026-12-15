// Package httpapi serves the admin user endpoints.
package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/users/usecase"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// Register adds the admin user endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.Admin, "/api/admin/users", h.list)
	r.Post(httpx.Admin, "/api/admin/users", h.create)
	r.Patch(httpx.Admin, "/api/admin/users", h.updateStatus)
	r.Post(httpx.Admin, "/api/admin/users/bulk-create", h.bulkCreate)
	r.Post(httpx.Admin, "/api/admin/users/bulk-assign", h.bulkAssign)
	registerSchemas(r)
}

func adminID(r *http.Request) string {
	identity, _ := httpx.Session(r.Context())
	return identity.UserID
}

// list answers validation failures with the shared error shape and the
// status for the failure code.
func (h *handlers) list(c *gin.Context) {
	result := h.Service.List(c.Request.Context(), c.Request.URL.Query())
	if !result.OK {
		httpx.WriteError(c, resultStatus(result), result.Message)
		return
	}
	c.JSON(http.StatusOK, result.Data)
}

func resultStatus[T any](result sharedusecase.Result[T]) int {
	switch result.Code {
	case sharedusecase.CodeInvalid:
		return http.StatusBadRequest
	case sharedusecase.CodeNotFound:
		return http.StatusNotFound
	default:
		return http.StatusInternalServerError
	}
}

type createRequest struct {
	Email    string  `json:"email" description:"The account e-mail; normalised to lower case." example:"anna@example.com" required:"true"`
	Password string  `json:"password" description:"The temporary password; its rules are checked by the server." example:"SekretneHaslo1!" required:"true"`
	Name     *string `json:"name,omitempty" description:"The display name of the new account." example:"Anna Kowalska"`
	Role     string  `json:"role,omitempty" description:"ADMIN or TENANT; defaults to TENANT." example:"TENANT" enum:"ADMIN,TENANT"`
	Status   string  `json:"status,omitempty" description:"PENDING, APPROVED or REJECTED; defaults to PENDING." example:"APPROVED" enum:"PENDING,APPROVED,REJECTED"`
}

func (h *handlers) create(c *gin.Context) {
	var body createRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	httpx.WriteResult(c, h.Service.Create(c.Request.Context(), usecase.CreateInput{
		AdminID: adminID(c.Request), Email: body.Email, Password: body.Password,
		Name: body.Name, Role: body.Role, Status: body.Status,
	}))
}

type statusRequest struct {
	UserID       string    `json:"userId" binding:"required" description:"The account to update." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Status       string    `json:"status" binding:"required" description:"PENDING, APPROVED or REJECTED." example:"APPROVED" enum:"PENDING,APPROVED,REJECTED" required:"true"`
	ApartmentIDs *[]string `json:"apartmentIds,omitempty" description:"When sent, the account's apartment assignments are replaced with this list." example:"[\"cmiqi2top0006x0ko1234abcd\"]"`
}

func (h *handlers) updateStatus(c *gin.Context) {
	var body statusRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	httpx.WriteResult(c, h.Service.UpdateStatus(c.Request.Context(), usecase.StatusInput{
		AdminID: adminID(c.Request), UserID: body.UserID, Status: body.Status, ApartmentIDs: body.ApartmentIDs,
	}))
}

type bulkRequest struct {
	ApartmentIDs []string `json:"apartmentIds" description:"The apartments the bulk action applies to." example:"[\"cmiqi2top0006x0ko1234abcd\"]" required:"true"`
}

func decodeBulkIDs(c *gin.Context) ([]string, bool) {
	var body bulkRequest
	if err := httpx.BindJSONValue(c, &body); err != nil || len(body.ApartmentIDs) == 0 {
		httpx.WriteResult(c, sharedusecase.Invalid[struct{}](usecase.NoApartmentsMessage))
		return nil, false
	}
	return body.ApartmentIDs, true
}

func (h *handlers) bulkCreate(c *gin.Context) {
	ids, ok := decodeBulkIDs(c)
	if !ok {
		return
	}
	httpx.WriteResult(c, h.Service.BulkCreate(c.Request.Context(), ids))
}

func (h *handlers) bulkAssign(c *gin.Context) {
	ids, ok := decodeBulkIDs(c)
	if !ok {
		return
	}
	httpx.WriteResult(c, h.Service.BulkAssign(c.Request.Context(), ids))
}
