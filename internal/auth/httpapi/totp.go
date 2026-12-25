package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

type totpConfirmRequest struct {
	Code          string   `json:"code" description:"The 6-digit TOTP code from the authenticator app." example:"123456" required:"true"`
	RecoveryCodes []string `json:"recoveryCodes" description:"The recovery codes returned by the setup endpoint." required:"true"`
}

type totpCodeRequest struct {
	Code string `json:"code" description:"The current 6-digit TOTP code from the authenticator app." example:"123456" required:"true"`
}

// setupTotp starts 2FA enrollment: generates a pending secret and returns
// the provisioning URI and recovery codes.
func (h *handlers) setupTotp(c *gin.Context) {
	identity, _ := httpx.Session(c.Request.Context())
	httpx.WriteResult(c, h.Service.SetupTotp(c.Request.Context(), identity.UserID))
}

// confirmTotp validates the TOTP code and enables 2FA on the account.
func (h *handlers) confirmTotp(c *gin.Context) {
	var body totpConfirmRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	identity, _ := httpx.Session(c.Request.Context())
	httpx.WriteResult(c, h.Service.ConfirmTotp(c.Request.Context(), identity.UserID, body.Code, body.RecoveryCodes))
}

// disableTotp validates the current TOTP code and disables 2FA.
func (h *handlers) disableTotp(c *gin.Context) {
	var body totpCodeRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	identity, _ := httpx.Session(c.Request.Context())
	result := h.Service.DisableTotp(c.Request.Context(), identity.UserID, body.Code)
	if result.OK {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return
	}
	httpx.WriteResult(c, result)
}

// regenerateRecoveryCodes validates the current TOTP code and returns a new
// set of recovery codes.
func (h *handlers) regenerateRecoveryCodes(c *gin.Context) {
	var body totpCodeRequest
	if !httpx.BindJSON(c, &body) {
		return
	}
	identity, _ := httpx.Session(c.Request.Context())
	httpx.WriteResult(c, h.Service.RegenerateRecoveryCodes(c.Request.Context(), identity.UserID, body.Code))
}

var _ = usecase.TotpSetupResult{}
