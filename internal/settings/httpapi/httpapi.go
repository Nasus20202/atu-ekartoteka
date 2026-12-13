// Package httpapi serves the application settings and the public privacy policy.
package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
	"github.com/nasus20202/atu-ekartoteka/internal/settings/usecase"
)

// Deps are what the endpoints need.
type Deps struct {
	Service *usecase.Service
}

type handlers struct {
	Deps
}

// settingsDto is every setting as the browser receives it.
type settingsDto struct {
	_                      struct{} `description:"Application settings as the browser receives them (history window, privacy policy text)."`
	TenantHistoryYearsBack int      `json:"tenantHistoryYearsBack" description:"How many years back tenants see payment history (0 means unlimited); an integer number of years." example:"3" required:"true"`
	PrivacyPolicy          *string  `json:"privacyPolicy" example:"# Polityka prywatności\n\nWspólnota administruje danymi lokatorów." required:"true" description:"The privacy policy text in Markdown; empty when none is set."`
}

// policyDto is the public privacy policy answer.
type policyDto struct {
	_             struct{} `description:"Stored privacy policy text (Markdown), rendered by the SPA; null content when none is stored."`
	PrivacyPolicy *string  `json:"privacyPolicy" example:"# Polityka prywatności\n\nWspólnota administruje danymi lokatorów." required:"true" description:"The privacy policy Markdown text; null when none is published."`
}

// Register adds the settings and privacy policy endpoints. The policy is
// public; the settings are admin-only. PATCH is the contract method of
// updateSettingsAction; PUT is accepted as the same partial update.
func Register(r *httpx.Router, deps Deps) {
	h := &handlers{Deps: deps}
	r.Get(httpx.Public, "/api/privacy", h.privacy)
	r.Get(httpx.Public, "/api/privacy-policy", h.privacy)
	r.Get(httpx.Admin, "/api/admin/settings", h.all)
	r.Patch(httpx.Admin, "/api/admin/settings", h.update)
	r.Put(httpx.Admin, "/api/admin/settings", h.update)
	registerSchemas(r)
}

func (h *handlers) privacy(c *gin.Context) {
	result := h.Service.PrivacyPolicy(c.Request.Context())
	if !result.OK {
		httpx.WriteResult(c.Writer, result)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, policyDto{PrivacyPolicy: result.Data})
}

func (h *handlers) all(c *gin.Context) {
	result := h.Service.All(c.Request.Context())
	if !result.OK {
		httpx.WriteResult(c.Writer, result)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, settingsDto{
		TenantHistoryYearsBack: result.Data.TenantHistoryYearsBack,
		PrivacyPolicy:          result.Data.PrivacyPolicy,
	})
}

func (h *handlers) update(c *gin.Context) {
	var body json.RawMessage
	if !httpx.BindJSON(c, &body) {
		return
	}
	result := h.Service.Update(c.Request.Context(), body)
	if !result.OK {
		httpx.WriteResult(c.Writer, result)
		return
	}
	httpx.WriteJSON(c.Writer, http.StatusOK, updatedValues(result.Data))
}

// updatedValues is the stored values of the updated keys only; a policy set
// to nil (unpublished) stays present as null.
func updatedValues(values settings.Values) map[string]any {
	out := map[string]any{}
	if values.TenantHistoryYearsBack != nil {
		out["tenantHistoryYearsBack"] = *values.TenantHistoryYearsBack
	}
	if values.HasPrivacyPolicy {
		out["privacyPolicy"] = values.PrivacyPolicy
	}
	return out
}
