package archtest

import (
	"bufio"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

const (
	modulePath = "github.com/nasus20202/atu-ekartoteka"
	// maxLines counts lines of code: blank lines and comments are not counted.
	maxLines = 200
)

var generatedHeader = regexp.MustCompile(`^// Code generated .* DO NOT EDIT\.$`)

// goFile is one Go source file of the repository.
type goFile struct {
	path      string // relative to the repository root, with slashes
	pkg       string // import path of its package
	imports   []string
	generated bool
	test      bool
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		require.NotEqual(t, dir, parent, "go.mod not found")
		dir = parent
	}
}

func loadFiles(t *testing.T) []goFile {
	t.Helper()
	root := repoRoot(t)
	files := []goFile{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			relative, _ := filepath.Rel(root, path)
			relative = filepath.ToSlash(relative)
			parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.ParseComments)
			if err != nil {
				return err
			}
			file := goFile{
				path: relative,
				pkg:  modulePath + "/" + filepath.ToSlash(filepath.Dir(relative)),
				test: strings.HasSuffix(relative, "_test.go"),
			}
			for _, spec := range parsed.Imports {
				imported, _ := strconv.Unquote(spec.Path.Value)
				file.imports = append(file.imports, imported)
			}
			for _, group := range parsed.Comments {
				for _, comment := range group.List {
					if generatedHeader.MatchString(comment.Text) {
						file.generated = true
					}
				}
			}
			files = append(files, file)
			return nil
		})
		require.NoError(t, err)
	}
	require.NotEqual(t, 0, len(files), "no Go files found")
	return files
}

// countCodeLines counts the lines that hold code, as the old max-lines rule
// did with skipBlankLines and skipComments.
func countCodeLines(t *testing.T, path string) int {
	t.Helper()
	file, err := os.Open(path)
	require.NoError(t, err)
	defer file.Close()

	lines, inBlock := 0, false
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if inBlock {
			_, after, closed := strings.Cut(line, "*/")
			if !closed {
				continue
			}
			inBlock, line = false, strings.TrimSpace(after)
		}
		if strings.HasPrefix(line, "/*") {
			_, after, closed := strings.Cut(line, "*/")
			if !closed {
				inBlock = true
				continue
			}
			line = strings.TrimSpace(after)
		}
		if line == "" || strings.HasPrefix(line, "//") {
			continue
		}
		lines++
	}
	err = scanner.Err()
	require.NoError(t, err)
	return lines
}

func TestFilesStayUnderTheLineLimit(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)
	for _, file := range loadFiles(t) {
		if file.generated || file.test {
			continue
		}
		lines := countCodeLines(t, filepath.Join(root, filepath.FromSlash(file.path)))
		assert.LessOrEqual(t, lines, maxLines, "%s has %d lines of code, the limit is %d: split it", file.path, lines, maxLines)
	}
}

func TestCountCodeLines(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "sample.go")
	source := "// Package sample.\npackage sample\n\n/* block\n   comment */\nvar a = 1 // trailing\n\n/* one line */ var b = 2\n"
	err := os.WriteFile(path, []byte(source), 0o600)
	require.NoError(t, err)
	got := countCodeLines(t, path)
	assert.Equal(t, 3, got, "counted %d lines of code, want 3", got)
}
