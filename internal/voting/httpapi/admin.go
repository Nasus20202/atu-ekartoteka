package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/clock"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
)

func (h *handlers) adminList(c *gin.Context) {
	writeResult(c, h.Service.AdminList(c.Request.Context(), voting.ParseListQuery(c.Request.URL.Query())))
}

func (h *handlers) createVoting(c *gin.Context) {
	var body votingInputRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeResult(c, h.Service.CreateVoting(c.Request.Context(), inputRequest(body), clock.Now(c.Request.Context())))
}

// inputRequest converts the bound wire shape into the domain input.
func inputRequest(body votingInputRequest) voting.InputRequest {
	questions := make([]voting.QuestionInput, len(body.Questions))
	for i, question := range body.Questions {
		questions[i] = voting.QuestionInput{Text: question.Text}
	}
	return voting.InputRequest{
		HoaID:        body.HoaID,
		Title:        body.Title,
		Description:  body.Description,
		EndsAt:       body.EndsAt,
		AllowAbstain: body.AllowAbstain,
		Questions:    questions,
	}
}

func (h *handlers) adminDetail(c *gin.Context) {
	writeResult(c, h.Service.AdminDetail(c.Request.Context(), c.Param(votingIDParam)))
}

func (h *handlers) updateVoting(c *gin.Context) {
	var body votingInputRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeResult(c, h.Service.UpdateVoting(c.Request.Context(), c.Param(votingIDParam), inputRequest(body), clock.Now(c.Request.Context())))
}

func (h *handlers) changeStatus(c *gin.Context) {
	var body statusRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeResult(c, h.Service.ChangeStatus(c.Request.Context(), c.Param(votingIDParam), body.Status, clock.Now(c.Request.Context())))
}

func (h *handlers) deleteVoting(c *gin.Context) {
	writeResult(c, h.Service.DeleteVoting(c.Request.Context(), c.Param(votingIDParam)))
}

func (h *handlers) notifyVoters(c *gin.Context) {
	var body notifyRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeResult(c, h.Service.NotifyVoters(c.Request.Context(), c.Param(votingIDParam), body.UserIDs, clock.Now(c.Request.Context())))
}

func (h *handlers) addMeetingBallot(c *gin.Context) {
	var body meetingBallotRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	writeResult(c, h.Service.AddMeetingBallot(c.Request.Context(), c.Param(votingIDParam),
		body.ApartmentID, body.Answers, clock.Now(c.Request.Context())))
}

func (h *handlers) removeMeetingBallot(c *gin.Context) {
	writeResult(c, h.Service.RemoveMeetingBallot(c.Request.Context(),
		c.Param(votingIDParam), c.Param(apartmentIDParam)))
}

// meetingApartmentsDto wraps the apartment list of the meeting ballot picker.
type meetingApartmentsDto struct {
	Apartments []voting.ApartmentOption `json:"apartments" description:"Apartments assigned to the caller that have data for this view, ordered by address; empty when the caller has none." required:"true"`
}

func (h *handlers) meetingApartments(c *gin.Context) {
	result := h.Service.ListMeetingApartments(c.Request.Context(), c.Param(votingIDParam), c.Query(searchParam))
	if !result.OK {
		writeResult(c, result)
		return
	}
	c.JSON(http.StatusOK, meetingApartmentsDto{Apartments: result.Data})
}
