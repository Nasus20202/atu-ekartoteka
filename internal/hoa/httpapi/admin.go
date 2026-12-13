package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/hoa"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// noticesDto is the notices answer.
type noticesDto struct {
	_                      struct{}        `description:"Associations carrying a dashboard notice, with header and footer texts."`
	HomeownersAssociations []hoa.NoticeDto `json:"homeownersAssociations" description:"Homeowners' associations listed for the caller or the admin, ordered by name." required:"true"`
}

type renameRequest struct {
	ID   string `json:"id" description:"cuid2 identifier of the record this object describes; stable across requests and never null." example:"cmiqi2top0006x0ko1234abcd" required:"true"`
	Name string `json:"name" description:"Display name of the record (association, account or meter); never empty in a complete record." example:"Jan Kowalski" required:"true"`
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
