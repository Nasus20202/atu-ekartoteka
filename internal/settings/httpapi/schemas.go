package httpapi

import (
	"net/http"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/settings"
)

type settingsUpdateRequest struct {
	TenantHistoryYearsBack *int    `json:"tenantHistoryYearsBack,omitempty" doc:"How many previous years residents see; must be 0 or at least 1 and at most 10." example:"2"`
	PrivacyPolicy          *string `json:"privacyPolicy,omitempty" doc:"The privacy policy Markdown text; must not contain unresolved [[placeholders]]."`
}

type updatedSettings struct {
	TenantHistoryYearsBack *int    `json:"tenantHistoryYearsBack,omitempty" doc:"The stored history window in years."`
	PrivacyPolicy          *string `json:"privacyPolicy,omitempty" doc:"The stored privacy policy text."`
}

func registerSchemas(r *httpx.Router) {
	r.RegisterSchema(http.MethodGet, "/api/privacy", httpx.RouteSchema{
		OperationID: "getPrivacyPolicy", Summary: "Read the public privacy policy",
		Description: "Public endpoint; no session is required. The stored privacy policy Markdown text, rendered by the SPA; answers null when none is stored.",
		Response:    policyDto{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/privacy-policy", httpx.RouteSchema{
		OperationID: "getPrivacyPolicyAlias", Summary: "Read the public privacy policy (alias path)",
		Description: "Public endpoint; no session is required. Alias of /api/privacy with exactly the same answer, kept so older links keep working.",
		Response:    policyDto{},
		ErrorCodes:  []string{httpx.CodeFailed},
	})
	r.RegisterSchema(http.MethodGet, "/api/admin/settings", httpx.RouteSchema{
		OperationID: "getSettings", Summary: "Read all application settings",
		Description: "Requires a signed-in administrator account. Every setting as the browser receives it.",
		Response:    settingsDto{},
		ErrorCodes:  []string{httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	})
	update := httpx.RouteSchema{
		OperationID: "updateSettings", Summary: "Update application settings",
		Description: "Requires a signed-in administrator account. Partial update: only the fields present change. The privacy policy must not contain unresolved [[placeholders]]; the history window must be 0 or 1-10 years. Answers the values that changed.",
		Request:     settingsUpdateRequest{}, Response: updatedSettings{},
		ErrorCodes: []string{httpx.CodeInvalid, httpx.CodeValidation, httpx.CodeUnauthenticated, httpx.CodeForbidden, httpx.CodeFailed},
	}
	r.RegisterSchema(http.MethodPatch, "/api/admin/settings", update)
	put := update
	put.OperationID = "updateSettingsViaPut"
	put.Summary = "Update application settings (PUT alias)"
	put.Description += " PUT is accepted as the same partial update as PATCH."
	r.RegisterSchema(http.MethodPut, "/api/admin/settings", put)
	_ = settings.Values{}
}
