package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

func (h *handlers) adminList(c *gin.Context) {
	writeResult(c.Writer, h.Service.AdminList(c.Request.Context(), voting.ParseListQuery(c.Request.URL.Query())))
}

func (h *handlers) createVoting(c *gin.Context) {
	raw, ok := rawBody(c)
	if !ok {
		return
	}
	writeResult(c.Writer, h.Service.CreateVoting(c.Request.Context(), raw, clock.Now(c.Request.Context())))
}

func (h *handlers) adminDetail(c *gin.Context) {
	writeResult(c.Writer, h.Service.AdminDetail(c.Request.Context(), c.Param(votingIDParam)))
}

func (h *handlers) updateVoting(c *gin.Context) {
	raw, ok := rawBody(c)
	if !ok {
		return
	}
	writeResult(c.Writer, h.Service.UpdateVoting(c.Request.Context(), c.Param(votingIDParam), raw, clock.Now(c.Request.Context())))
}

func (h *handlers) changeStatus(c *gin.Context) {
	body, ok := fields(c)
	if !ok {
		return
	}
	var status string
	_ = json.Unmarshal(body["status"], &status)
	writeResult(c.Writer, h.Service.ChangeStatus(c.Request.Context(), c.Param(votingIDParam), status, clock.Now(c.Request.Context())))
}

func (h *handlers) deleteVoting(c *gin.Context) {
	writeResult(c.Writer, h.Service.DeleteVoting(c.Request.Context(), c.Param(votingIDParam)))
}

func (h *handlers) notifyVoters(c *gin.Context) {
	body, ok := fields(c)
	if !ok {
		return
	}
	var userIDs []string
	if err := json.Unmarshal(body["userIds"], &userIDs); err != nil {
		userIDs = nil
	}
	writeResult(c.Writer, h.Service.NotifyVoters(c.Request.Context(), c.Param(votingIDParam), userIDs, clock.Now(c.Request.Context())))
}

func (h *handlers) addMeetingBallot(c *gin.Context) {
	body, ok := fields(c)
	if !ok {
		return
	}
	var apartmentID string
	_ = json.Unmarshal(body["apartmentId"], &apartmentID)
	writeResult(c.Writer, h.Service.AddMeetingBallot(c.Request.Context(), c.Param(votingIDParam),
		apartmentID, anyValue(body["answers"]), clock.Now(c.Request.Context())))
}

func (h *handlers) removeMeetingBallot(c *gin.Context) {
	writeResult(c.Writer, h.Service.RemoveMeetingBallot(c.Request.Context(),
		c.Param(votingIDParam), c.Param(apartmentIDParam)))
}

// meetingApartmentsDto wraps the picker answer of the old apartments route.
type meetingApartmentsDto struct {
	Apartments []voting.ApartmentOption `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
}

func (h *handlers) meetingApartments(c *gin.Context) {
	result := h.Service.ListMeetingApartments(c.Request.Context(), c.Param(votingIDParam), c.Query(searchParam))
	if !result.OK {
		writeResult(c.Writer, result)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, meetingApartmentsDto{Apartments: result.Data})
}
