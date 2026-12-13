package swagger

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTagForGroupsPathsByArea(t *testing.T) {
	t.Parallel()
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
		got := tagFor(path)
		assert.Equal(t, want, got, "tagFor(%q) = %q, want %q", path, got, want)
	}
}

func TestAreaTagsListsOnlyUsedAreasInDocumentOrder(t *testing.T) {
	t.Parallel()
	used := map[string]bool{tagSystem: true, tagHealth: true}
	tags := areaTags(used)
	require.Equal(t, 2, len(tags), "areaTags returned %d tags, want 2", len(tags))
	assert.Equal(t, tagHealth, tags[0].Name, "areaTags order = %s, %s; want Health, System", tags[0].Name, tags[1].Name)
	assert.Equal(t, tagSystem, tags[1].Name, "areaTags order = %s, %s; want Health, System", tags[0].Name, tags[1].Name)
	for _, tag := range tags {
		assert.NotNil(t, tag.Description, "tag %s has no description", tag.Name)
		assert.NotEqual(t, "", *tag.Description, "tag %s has no description", tag.Name)
	}
}

func TestEveryAreaTagHasADescription(t *testing.T) {
	t.Parallel()
	for _, name := range tagOrder {
		assert.NotEqual(t, "", tagDescriptions[name], "tag %s has no description", name)
	}
}
