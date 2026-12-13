package webshell

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestInjectHeadRegions(t *testing.T) {
	if got := injectHead("<html>no markers</html>", "HEAD"); got != "<html>no markers</html>" {
		t.Errorf("no start marker = %q", got)
	}
	shell := "<head>" + headStart + "old" // no end marker
	if got := injectHead(shell, "HEAD"); got != shell {
		t.Errorf("no end marker = %q", got)
	}
	full := "a" + headStart + "old" + headEnd + "z"
	if got := injectHead(full, "NEW"); got != "aNEWz" {
		t.Errorf("replaced = %q", got)
	}
}

func TestMustPanicsOnError(t *testing.T) {
	must(nil) // must not panic
	defer func() {
		if recovered := recover(); recovered == nil {
			t.Error("must(err) must panic")
		}
	}()
	must(errors.New("store down"))
}

func TestParseRoutesValidation(t *testing.T) {
	if _, err := parseRoutes([]byte(`{`)); err == nil {
		t.Error("malformed JSON must fail")
	}
	if _, err := parseRoutes([]byte(`[{"pattern":"relative"}]`)); err == nil {
		t.Error("pattern without slash must fail")
	}
	if _, err := parseRoutes([]byte(`[{"pattern":"/x","guard":"BOGUS"}]`)); err == nil {
		t.Error("unknown guard must fail")
	}
	routes, err := parseRoutes([]byte(`[{"pattern":"/x"},{"pattern":"/y/:id","guard":"admin"}]`))
	if err != nil {
		t.Fatal(err)
	}
	if routes[0].Guard != GuardPublic {
		t.Errorf("default guard = %q", routes[0].Guard)
	}
	if len(routes[1].segments) != 2 {
		t.Errorf("segments = %v", routes[1].segments)
	}
	if got := LoadRoutes(); len(got) == 0 {
		t.Error("embedded routes must load")
	}
	if got := splitPath("/"); len(got) != 0 {
		t.Errorf("root segments = %v", got)
	}
	if got := splitPath(""); len(got) != 0 {
		t.Errorf("empty segments = %v", got)
	}
}

func TestUnauthenticatedSwaggerTargets(t *testing.T) {
	for path, wantFragment := range map[string]string{
		"/swagger":          "%2Fswagger%2Findex.html",
		"/swagger/":         "%2Fswagger%2Findex.html",
		"/swagger/doc.json": "%2Fswagger%2Fdoc.json",
	} {
		got, ok := unauthenticatedTarget(false, http.MethodGet, path, "")
		if !ok || !strings.Contains(got, wantFragment) {
			t.Errorf("%s = %q %v, want fragment %q", path, got, ok, wantFragment)
		}
	}
}

func TestIndexFallbackAndCaching(t *testing.T) {
	dir := t.TempDir()
	shell := &Shell{webDir: dir, logger: zap.NewNop()}

	// Missing build: the built-in fallback shell is served and cached.
	if got := shell.index(); !strings.Contains(got, "<html") && got == "" {
		t.Errorf("fallback = %q", got[:min(len(got), 40)])
	}
	if got := shell.index(); got == "" {
		t.Error("cached fallback must be returned")
	}

	// A real build is read once and served from the cache while its stamp
	// is unchanged.
	path := filepath.Join(dir, indexFile)
	if err := os.WriteFile(path, []byte("<html>real build</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := shell.index(); got != "<html>real build</html>" {
		t.Errorf("real index = %q", got)
	}
	if got := shell.index(); got != "<html>real build</html>" {
		t.Errorf("cached index = %q", got)
	}
}
