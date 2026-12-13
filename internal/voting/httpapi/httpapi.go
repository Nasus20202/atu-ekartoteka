// Package httpapi serves the voting endpoints.
package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	sharedusecase "github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"
)

const (
	bodyTooLarge     = "Request is too large"
	votingIDParam    = "votingId"
	actionParam      = "action"
	apartmentIDParam = "apartmentId"
	tokenParam       = "token"
	searchParam      = "search"

	confirmSegment     = "confirm"
	confirmationAction = "confirmation"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// AwaitingDto is the badge count of the navigation.
type AwaitingDto struct {
	Count int `json:"count" description:"Number of records in the group; a count, never negative." example:"3" required:"true"`
}

// Register adds the voting endpoints.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.User, "/api/votings/awaiting", h.awaiting)
	r.Get(httpx.User, "/api/votings", h.tenantList)
	r.Get(httpx.User, "/api/votings/:votingId", h.tenantDetail)
	// One pattern for both POSTs: "POST /api/votings/{id}/confirmation" and
	// "POST /api/votings/confirm/:token" would conflict in the mux (both
	// match /api/votings/confirm/confirmation), so voteAction dispatches.
	r.Post(httpx.User, "/api/votings/:votingId/:action", h.voteAction)
	r.Get(httpx.User, "/api/votings/confirm/:token", h.voteLink)
	r.Get(httpx.User, "/api/dashboard/votings", h.dashboardVotings)

	r.Get(httpx.Admin, "/api/admin/votings", h.adminList)
	r.Post(httpx.Admin, "/api/admin/votings", h.createVoting)
	r.Get(httpx.Admin, "/api/admin/votings/:votingId", h.adminDetail)
	r.Put(httpx.Admin, "/api/admin/votings/:votingId", h.updateVoting)
	r.Post(httpx.Admin, "/api/admin/votings/:votingId/status", h.changeStatus)
	r.Delete(httpx.Admin, "/api/admin/votings/:votingId", h.deleteVoting)
	r.Post(httpx.Admin, "/api/admin/votings/:votingId/notify", h.notifyVoters)
	r.Post(httpx.Admin, "/api/admin/votings/:votingId/meeting-ballots", h.addMeetingBallot)
	r.Delete(httpx.Admin, "/api/admin/votings/:votingId/meeting-ballots/:apartmentId", h.removeMeetingBallot)
	r.Get(httpx.Admin, "/api/admin/votings/:votingId/apartments", h.meetingApartments)
	registerSchemas(r)
}

func writeResult[T any](w http.ResponseWriter, result sharedusecase.Result[T]) {
	if result.Code == usecase.CodeForbidden {
		httpx.WriteErrorCode(w, http.StatusForbidden, httpx.UnauthorizedMessage, httpx.CodeForbidden)
		return
	}
	httpx.WriteResult(w, result)
}

// fields reads a JSON object body. A body that is not an object reads as no
// fields from the JSON body; an oversized one is refused.
func fields(c *gin.Context) (map[string]json.RawMessage, bool) {
	var body map[string]json.RawMessage
	if err := httpx.BindJSONValue(c, &body); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			httpx.WriteError(c.Writer, http.StatusRequestEntityTooLarge, bodyTooLarge)
			return nil, false
		}
		return map[string]json.RawMessage{}, true
	}
	if body == nil {
		body = map[string]json.RawMessage{}
	}
	return body, true
}

// anyValue decodes a raw JSON value the way callers send it.
func anyValue(raw json.RawMessage) any {
	if len(raw) == 0 {
		return nil
	}
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return nil
	}
	return value
}

// rawBody returns the whole request body as a decoded JSON value.
func rawBody(c *gin.Context) (any, bool) {
	body, ok := fields(c)
	if !ok {
		return nil, false
	}
	raw, _ := json.Marshal(body)
	return anyValue(raw), true
}

func userID(r *http.Request) string {
	identity, _ := httpx.Session(r.Context())
	return identity.UserID
}

func (h *handlers) awaiting(c *gin.Context) {
	count, approved, err := h.Service.CountAwaiting(c.Request.Context(), userID(c.Request), clock.Now(c.Request.Context()))
	if err != nil {
		panic(err) // reported by the recovery middleware as a failed request
	}
	if !approved {
		httpx.WriteErrorCode(c.Writer, http.StatusForbidden, httpx.UnauthorizedMessage, httpx.CodeForbidden)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, AwaitingDto{Count: count})
}
