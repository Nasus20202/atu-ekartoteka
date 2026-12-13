// Package httpapi serves the admin user endpoints.
package httpapi

import (
	"encoding/json"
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
		httpx.WriteError(c.Writer, resultStatus(result), result.Message)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, result.Data)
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

// createRequest carries the fields as sent; the use case checks their types.
type createRequest struct {
	Email    json.RawMessage `json:"email"`
	Password json.RawMessage `json:"password"`
	Name     json.RawMessage `json:"name"`
	Role     json.RawMessage `json:"role"`
	Status   json.RawMessage `json:"status"`
}

func (h *handlers) create(c *gin.Context) {
	var body createRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	email := rawString(body.Email)
	password := rawString(body.Password)
	httpx.WriteResult(c.Writer, h.Service.Create(c.Request.Context(), usecase.CreateInput{
		AdminID: adminID(c.Request), Email: email, Password: password,
		Name: body.Name, Role: body.Role, Status: body.Status,
	}))
}

// statusRequest carries the fields as sent; the use case checks their types.
type statusRequest struct {
	UserID       json.RawMessage `json:"userId"`
	Status       json.RawMessage `json:"status"`
	ApartmentIDs json.RawMessage `json:"apartmentIds"`
}

func (h *handlers) updateStatus(c *gin.Context) {
	var body statusRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	httpx.WriteResult(c.Writer, h.Service.UpdateStatus(c.Request.Context(), usecase.StatusInput{
		AdminID: adminID(c.Request), UserID: body.UserID, Status: body.Status, ApartmentIDs: body.ApartmentIDs,
	}))
}

// bulkRequest carries the apartment ids as sent.
type bulkRequest struct {
	ApartmentIDs json.RawMessage `json:"apartmentIds"`
}

func decodeBulkIDs(c *gin.Context) ([]string, bool) {
	var body bulkRequest
	if err := httpx.BindJSONValue(c, &body); err != nil {
		httpx.WriteResult(c.Writer, sharedusecase.Invalid[struct{}](usecase.NoApartmentsMessage))
		return nil, false
	}
	var ids []string
	if err := json.Unmarshal(body.ApartmentIDs, &ids); err != nil || len(ids) == 0 {
		httpx.WriteResult(c.Writer, sharedusecase.Invalid[struct{}](usecase.NoApartmentsMessage))
		return nil, false
	}
	return ids, true
}

func (h *handlers) bulkCreate(c *gin.Context) {
	ids, ok := decodeBulkIDs(c)
	if !ok {
		return
	}
	httpx.WriteResult(c.Writer, h.Service.BulkCreate(c.Request.Context(), ids))
}

func (h *handlers) bulkAssign(c *gin.Context) {
	ids, ok := decodeBulkIDs(c)
	if !ok {
		return
	}
	httpx.WriteResult(c.Writer, h.Service.BulkAssign(c.Request.Context(), ids))
}

func rawString(raw json.RawMessage) string {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return ""
	}
	return value
}
