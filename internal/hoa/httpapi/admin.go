package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// noticesDto is the notices answer.
type noticesDto struct {
	HomeownersAssociations []hoa.NoticeDto `json:"homeownersAssociations"`
}

type renameRequest struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

const noticesAttempt = "Unauthorized HOA notices attempt"

func (h *handlers) notices(c *gin.Context) {
	result := h.Service.Notices(c.Request.Context())
	if !result.OK {
		httpx.WriteResult(c.Writer, result)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, noticesDto{HomeownersAssociations: result.Data})
}

func (h *handlers) rename(c *gin.Context) {
	var body renameRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	httpx.WriteResult(c.Writer, h.Service.Rename(c.Request.Context(), body.ID, body.Name))
}
