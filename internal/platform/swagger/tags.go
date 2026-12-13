package swagger

import (
	"strings"

	"github.com/swaggest/openapi-go/openapi31"
)

// Operation tags group the API by area; the tag descriptions are part of
// the document and listed in the order the areas are read.
const (
	tagHealth        = "Health"
	tagAuth          = "Auth"
	tagAccount       = "Account"
	tagTenant        = "Tenant data"
	tagSettlements   = "Settlements"
	tagVoting        = "Voting"
	tagAdminHOAs     = "Admin: HOAs"
	tagAdminAparts   = "Admin: apartments"
	tagAdminUsers    = "Admin: users"
	tagAdminImport   = "Admin: import"
	tagAdminSettings = "Admin: settings"
	tagSystem        = "System"
)

// areaTags lists the tags of the used areas, in documentation order.
func areaTags(used map[string]bool) []openapi31.Tag {
	var tags []openapi31.Tag
	for _, name := range tagOrder {
		if used[name] {
			description := tagDescriptions[name]
			tags = append(tags, openapi31.Tag{Name: name, Description: &description})
		}
	}
	return tags
}

var tagOrder = []string{
	tagHealth, tagAuth, tagAccount, tagTenant, tagSettlements, tagVoting,
	tagAdminHOAs, tagAdminAparts, tagAdminUsers, tagAdminImport, tagAdminSettings, tagSystem,
}

var tagDescriptions = map[string]string{
	tagHealth:        "Liveness and readiness probes used by the platform.",
	tagAuth:          "Sign-in, registration, password reset and e-mail verification. The public forms answer 200 with a result object so the answer never reveals whether an account exists.",
	tagAccount:       "The signed-in account: profile, e-mail verification resend and the caller record.",
	tagTenant:        "Charges, payments and dashboard data of apartments assigned to the caller only.",
	tagSettlements:   "Utility and annual settlement documents of the signed-in tenant's apartments.",
	tagVoting:        "Ballots, confirmations by e-mail link, meeting ballots and results.",
	tagAdminHOAs:     "Homeowners' associations: rename and notices.",
	tagAdminAparts:   "Apartments of every association, activation and the unassigned pool.",
	tagAdminUsers:    "User administration: listing, status changes, bulk creation and assignment.",
	tagAdminImport:   "Import of the legacy HOA exports and on-demand database validation, plus the settlement printout import.",
	tagAdminSettings: "Application settings and the privacy policy text.",
	tagSystem:        "Platform administration, public configuration and the privacy policy.",
}

// tagFor groups a path under an OpenAPI tag, by its area.
func tagFor(path string) string {
	switch {
	case strings.HasPrefix(path, "/api/auth"):
		return tagAuth
	case strings.HasPrefix(path, "/api/account"):
		return tagAccount
	case strings.HasPrefix(path, "/api/admin/import"):
		return tagAdminImport
	case strings.HasPrefix(path, "/api/admin/hoa"):
		return tagAdminHOAs
	case strings.HasPrefix(path, "/api/admin/apartments"), strings.HasPrefix(path, "/api/admin/unassigned-apartments"):
		return tagAdminAparts
	case strings.HasPrefix(path, "/api/admin/users"):
		return tagAdminUsers
	case strings.HasPrefix(path, "/api/admin/settings"):
		return tagAdminSettings
	case strings.HasPrefix(path, "/api/admin/votings"), strings.HasPrefix(path, "/api/votings"):
		return tagVoting
	case strings.HasPrefix(path, "/api/settlements"):
		return tagSettlements
	case strings.HasPrefix(path, "/api/charges"), strings.HasPrefix(path, "/api/payments"), strings.HasPrefix(path, "/api/dashboard"):
		return tagTenant
	case strings.HasPrefix(path, "/api/health"):
		return tagHealth
	default:
		return tagSystem
	}
}
