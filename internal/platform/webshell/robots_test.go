package webshell

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testRobotsToday = "User-Agent: *\nAllow: /\nDisallow: /api/\nDisallow: /dashboard\nDisallow: /admin\n\n"
	testRobotsNew   = "User-Agent: *\nAllow: /\nDisallow: /api/\nDisallow: /reports\n\n"
)

func TestRobotsBodyKeepsTodaysSections(t *testing.T) {
	t.Parallel()
	assert.Equal(t, testRobotsToday, robotsBody(LoadRoutes()))
}

func TestRobotsBodyDeniesANewGuardedSection(t *testing.T) {
	t.Parallel()
	routes, err := parseRoutes([]byte(`[
		{ "pattern": "/", "guard": "root" },
		{ "pattern": "/reports/:id", "guard": "admin" },
		{ "pattern": "/reports", "guard": "admin" }
	]`))
	require.NoError(t, err)
	assert.Equal(t, testRobotsNew, robotsBody(routes))
}

func TestRobotsBodyIgnoresPublicRoutesAndTheRoot(t *testing.T) {
	t.Parallel()
	routes, err := parseRoutes([]byte(`[
		{ "pattern": "/", "guard": "root" },
		{ "pattern": "/login", "public": { "description": "Sign in." } }
	]`))
	require.NoError(t, err)
	assert.Equal(t, "User-Agent: *\nAllow: /\nDisallow: /api/\n\n", robotsBody(routes))
}
