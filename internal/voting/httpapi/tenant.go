package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

func (h *handlers) tenantList(c *gin.Context) {
	writeResult(c.Writer, h.Service.TenantVotings(c.Request.Context(), userID(c.Request),
		voting.TenantVisibleStatuses, clock.Now(c.Request.Context())))
}

func (h *handlers) dashboardVotings(c *gin.Context) {
	writeResult(c.Writer, h.Service.DashboardVotings(c.Request.Context(), userID(c.Request), clock.Now(c.Request.Context())))
}

func (h *handlers) tenantDetail(c *gin.Context) {
	writeResult(c.Writer, h.Service.TenantDetail(c.Request.Context(), userID(c.Request),
		c.Param(votingIDParam), clock.Now(c.Request.Context())))
}

// voteAction serves POST /api/votings/{id}/confirmation (request a link)
// and POST /api/votings/confirm/:token (confirm a ballot); see Register.
func (h *handlers) voteAction(c *gin.Context) {
	body, ok := fields(c)
	if !ok {
		return
	}
	switch {
	case c.Param(votingIDParam) == confirmSegment:
		writeResult(c.Writer, h.Service.ConfirmVote(c.Request.Context(), userID(c.Request),
			c.Param(actionParam), declared(body["declared"]), clock.Now(c.Request.Context())))
	case c.Param(actionParam) == confirmationAction:
		writeResult(c.Writer, h.Service.RequestConfirmation(c.Request.Context(), userID(c.Request),
			c.Param(votingIDParam), body["answers"], clock.Now(c.Request.Context())))
	default:
		httpx.WriteError(c.Writer, http.StatusNotFound, "Not found")
	}
}

func (h *handlers) voteLink(c *gin.Context) {
	writeResult(c.Writer, h.Service.ResolveLink(c.Request.Context(), userID(c.Request),
		c.Param(tokenParam), clock.Now(c.Request.Context())))
}

func declared(raw json.RawMessage) bool {
	var value bool
	return json.Unmarshal(raw, &value) == nil && value
}
