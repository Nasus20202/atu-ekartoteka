package swagger

import (
	"testing"
)

func TestTagForGroupsPathsByArea(t *testing.T) {
	cases := map[string]string{
		"/api/auth/session":                  tagAuth,
		"/api/account/verification":          tagAccount,
		"/api/admin/import/validate":         tagAdminImport,
		"/api/admin/hoa/{hoaId}":             tagAdminHOAs,
		"/api/admin/apartments/{id}":         tagAdminAparts,
		"/api/admin/unassigned-apartments":   tagAdminAparts,
		"/api/admin/users":                   tagAdminUsers,
		"/api/admin/settings/privacy":        tagAdminSettings,
		"/api/admin/votings/{votingId}":      tagVoting,
		"/api/votings/{votingId}/{action}":   tagVoting,
		"/api/settlements/apartments/{id}":   tagSettlements,
		"/api/charges/{id}":                  tagTenant,
		"/api/payments/{apartmentId}/{year}": tagTenant,
		"/api/dashboard":                     tagTenant,
		"/api/health":                        tagHealth,
		"/api/unknown":                       tagSystem,
	}
	for path, want := range cases {
		if got := tagFor(path); got != want {
			t.Errorf("tagFor(%q) = %q, want %q", path, got, want)
		}
	}
}

func TestAreaTagsListsOnlyUsedAreasInDocumentOrder(t *testing.T) {
	used := map[string]bool{tagSystem: true, tagHealth: true}
	tags := areaTags(used)
	if len(tags) != 2 {
		t.Fatalf("areaTags returned %d tags, want 2", len(tags))
	}
	if tags[0].Name != tagHealth || tags[1].Name != tagSystem {
		t.Errorf("areaTags order = %s, %s; want Health, System", tags[0].Name, tags[1].Name)
	}
	for _, tag := range tags {
		if tag.Description == nil || *tag.Description == "" {
			t.Errorf("tag %s has no description", tag.Name)
		}
	}
}

func TestEveryAreaTagHasADescription(t *testing.T) {
	for _, name := range tagOrder {
		if tagDescriptions[name] == "" {
			t.Errorf("tag %s has no description", name)
		}
	}
}
