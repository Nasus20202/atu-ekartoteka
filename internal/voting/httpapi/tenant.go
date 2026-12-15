package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

// notFoundMessage answers a voting the caller cannot see.
const notFoundMessage = "Not found"

func (h *handlers) tenantList(c *gin.Context) {
	writeResult(c, h.Service.TenantVotings(c.Request.Context(), userID(c.Request),
		voting.TenantVisibleStatuses, clock.Now(c.Request.Context())))
}

func (h *handlers) dashboardVotings(c *gin.Context) {
	writeResult(c, h.Service.DashboardVotings(c.Request.Context(), userID(c.Request), clock.Now(c.Request.Context())))
}

func (h *handlers) tenantDetail(c *gin.Context) {
	writeResult(c, h.Service.TenantDetail(c.Request.Context(), userID(c.Request),
		c.Param(votingIDParam), clock.Now(c.Request.Context())))
}

// voteAction serves POST /api/votings/{id}/confirmation (request a link)
// and POST /api/votings/confirm/:token (confirm a ballot); see Register.
func (h *handlers) voteAction(c *gin.Context) {
	var body voteActionRequestBody
	if !httpx.BindJSON(c, &body) {
		return
	}
	switch {
	case c.Param(votingIDParam) == confirmSegment:
		writeResult(c, h.Service.ConfirmVote(c.Request.Context(), userID(c.Request),
			c.Param(actionParam), body.Declared != nil && *body.Declared, clock.Now(c.Request.Context())))
	case c.Param(actionParam) == confirmationAction:
		writeResult(c, h.Service.RequestConfirmation(c.Request.Context(), userID(c.Request),
			c.Param(votingIDParam), body.Answers, clock.Now(c.Request.Context())))
	default:
		httpx.WriteError(c, http.StatusNotFound, notFoundMessage)
	}
}

func (h *handlers) voteLink(c *gin.Context) {
	writeResult(c, h.Service.ResolveLink(c.Request.Context(), userID(c.Request),
		c.Param(tokenParam), clock.Now(c.Request.Context())))
}
