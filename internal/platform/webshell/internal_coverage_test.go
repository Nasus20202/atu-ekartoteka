package webshell

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestInjectHeadRegions(t *testing.T) {
	t.Parallel()
	got := injectHead("<html>no markers</html>", "HEAD")
	assert.Equal(t, "<html>no markers</html>", got, "no start marker = %q", got)
	shell := "<head>" + headStart + "old" // no end marker
	got = injectHead(shell, "HEAD")
	assert.Equal(t, shell, got, "no end marker = %q", got)
	full := "a" + headStart + "old" + headEnd + "z"
	got = injectHead(full, "NEW")
	assert.Equal(t, "aNEWz", got, "replaced = %q", got)
}

func TestMustPanicsOnError(t *testing.T) {
	t.Parallel()
	must(nil) // must not panic
	defer func() {
		recovered := recover()
		assert.NotNil(t, recovered, "must(err) must panic")
	}()
	must(errors.New("store down"))
}

func TestParseRoutesValidation(t *testing.T) {
	t.Parallel()
	_, err := parseRoutes([]byte(`{`))
	assert.NotNil(t, err, "malformed JSON must fail")
	_, err = parseRoutes([]byte(`[{"pattern":"relative"}]`))
	assert.NotNil(t, err, "pattern without slash must fail")
	_, err = parseRoutes([]byte(`[{"pattern":"/x","guard":"BOGUS"}]`))
	assert.NotNil(t, err, "unknown guard must fail")
	routes, err := parseRoutes([]byte(`[{"pattern":"/x"},{"pattern":"/y/:id","guard":"admin"}]`))
	require.NoError(t, err)
	assert.Equal(t, GuardPublic, routes[0].Guard, "default guard = %q", routes[0].Guard)
	assert.Equal(t, 2, len(routes[1].segments), "segments = %v", routes[1].segments)
	got := LoadRoutes()
	assert.NotEqual(t, 0, len(got), "embedded routes must load")
	got22 := splitPath("/")
	assert.Equal(t, 0, len(got22), "root segments = %v", got22)
	got2 := splitPath("")
	assert.Equal(t, 0, len(got2), "empty segments = %v", got2)
}

func TestUnauthenticatedSwaggerTargets(t *testing.T) {
	t.Parallel()
	for path, wantFragment := range map[string]string{
		"/swagger":          "%2Fswagger%2Findex.html",
		"/swagger/":         "%2Fswagger%2Findex.html",
		"/swagger/doc.json": "%2Fswagger%2Fdoc.json",
	} {
		got, ok := unauthenticatedTarget(false, http.MethodGet, path, "")
		assert.True(t, ok, "%s = %q %v, want fragment %q", path, got, ok, wantFragment)
		assert.True(t, strings.Contains(got, wantFragment), "%s = %q %v, want fragment %q", path, got, ok, wantFragment)
	}
}

func TestIndexFallbackAndCaching(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	shell := &Shell{webDir: dir, logger: zap.NewNop()}

	// Missing build: the built-in fallback shell is served and cached.
	got := shell.index()
	assert.False(t, !strings.Contains(got, "<html") && got == "", "fallback = %q", got[:min(len(got), 40)])
	got = shell.index()
	assert.NotEqual(t, "", got, "cached fallback must be returned")

	// A real build is read once and served from the cache while its stamp
	// is unchanged.
	path := filepath.Join(dir, indexFile)
	err := os.WriteFile(path, []byte("<html>real build</html>"), 0o600)
	require.NoError(t, err)
	got = shell.index()
	assert.Equal(t, "<html>real build</html>", got, "real index = %q", got)
	got = shell.index()
	assert.Equal(t, "<html>real build</html>", got, "cached index = %q", got)
}
