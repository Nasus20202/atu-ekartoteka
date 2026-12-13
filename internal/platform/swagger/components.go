package swagger

import (
	"strings"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
)

// tagFor groups a path under an OpenAPI tag, by its area.
func tagFor(path string) (name, description string) {
	switch {
	case strings.HasPrefix(path, "/api/auth"):
		return "Auth", "Sign-in, registration, password reset and e-mail verification. The public forms answer 200 with a result object so the answer never reveals whether an account exists."
	case strings.HasPrefix(path, "/api/account"):
		return "Account", "The signed-in account: profile, e-mail verification resend and the caller record."
	case strings.HasPrefix(path, "/api/admin/import"):
		return "Admin: import", "Import of the legacy HOA exports and on-demand database validation, plus the settlement printout import."
	case strings.HasPrefix(path, "/api/admin/hoa"):
		return "Admin: HOAs", "Homeowners' associations: rename and notices."
	case strings.HasPrefix(path, "/api/admin/apartments"), strings.HasPrefix(path, "/api/admin/unassigned-apartments"):
		return "Admin: apartments", "Apartments of every association, activation and the unassigned pool."
	case strings.HasPrefix(path, "/api/admin/users"):
		return "Admin: users", "User administration: listing, status changes, bulk creation and assignment."
	case strings.HasPrefix(path, "/api/admin/settings"):
		return "Admin: settings", "Application settings and the privacy policy text."
	case strings.HasPrefix(path, "/api/admin/votings"), strings.HasPrefix(path, "/api/votings"):
		return "Voting", "Ballots, confirmations by e-mail link, meeting ballots and results."
	case strings.HasPrefix(path, "/api/settlements"):
		return "Settlements", "Utility and annual settlement documents of the signed-in tenant's apartments."
	case strings.HasPrefix(path, "/api/charges"), strings.HasPrefix(path, "/api/payments"), strings.HasPrefix(path, "/api/dashboard"):
		return "Tenant data", "Charges, payments and dashboard data of apartments assigned to the caller only."
	case strings.HasPrefix(path, "/api/health"):
		return "Health", "Liveness and readiness probes used by the platform."
	case strings.HasPrefix(path, "/api/admin"):
		return "System", "Platform administration and database statistics."
	default:
		return "System", "Health probes, public configuration and the privacy policy."
	}
}

func policyDescription(policy string) string {
	switch policy {
	case "Admin":
		return "Requires a signed-in administrator session."
	case "User":
		return "Requires a signed-in session."
	default:
		return "Public endpoint."
	}
}

func errorComponent() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []string{"code", "message"},
		"description": "The one error shape of every endpoint; the SPA maps " +
			"code to a Polish message and falls back to message.",
		"properties": map[string]any{
			"code": map[string]any{
				"type":        "string",
				"enum":        stringsToAny(httpx.ErrorCodes),
				"description": "Stable machine-readable code of the failure.",
				"example":     "invalid",
			},
			"message": map[string]any{
				"type":        "string",
				"description": "English human-readable message, safe to show to developers; the SPA maps the code to Polish.",
				"example":     "Invalid request data",
			},
			"fields": map[string]any{
				"type":                 "object",
				"description":          "Per-field validation messages for 422 answers, keyed by field name.",
				"additionalProperties": map[string]any{"type": "string"},
				"example":              map[string]any{"email": "Nieprawidłowy adres e-mail"},
			},
		},
	}
}

func paginationComponent() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "Pagination fields of a list answer.",
		"required":    []string{"page", "limit", "total"},
		"properties": map[string]any{
			"page":  map[string]any{"type": "integer", "format": "int64", "description": "The current page, starting at 1.", "example": 1},
			"limit": map[string]any{"type": "integer", "format": "int64", "description": "How many rows one page holds.", "example": 20},
			"total": map[string]any{"type": "integer", "format": "int64", "description": "How many rows match in total.", "example": 42},
		},
	}
}

func errorResponse(description string) map[string]any {
	return map[string]any{
		"description": description,
		"content":     map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/Error"}}},
	}
}

// tagOrder is the documentation order of the API areas.
var tagOrder = []string{
	"Health", "Auth", "Account", "Tenant data", "Settlements", "Voting",
	"Admin: HOAs", "Admin: apartments", "Admin: users", "Admin: import", "Admin: settings", "System",
}
