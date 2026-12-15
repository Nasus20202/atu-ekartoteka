package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// messageSuffix names the constants that hold an English message the
	// server answers with.
	messageSuffix = "Message"
	// translationsFile is the SPA table of the Polish texts, keyed by the
	// English message.
	translationsFile = "web/src/platform/api/exact-messages.ts"
	exactTableStart  = "export const EXACT_MESSAGES"
)

// keyLine matches a key of the exact-message table: a quoted or bare key
// followed by a colon at the start of a line.
var keyLine = regexp.MustCompile(`^\s*(?:'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"|([A-Za-z_]\w*)):`)

// serverMessage is one English message constant of the server.
type serverMessage struct {
	where string
	text  string
}

// serverMessages lists the string constants named ...Message in the
// non-test Go files under internal/.
func serverMessages(t *testing.T) []serverMessage {
	t.Helper()
	root := repoRoot(t)
	found := []serverMessage{}
	err := filepath.WalkDir(filepath.Join(root, "internal"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(root, path)
		for _, decl := range parsed.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || (gen.Tok != token.CONST && gen.Tok != token.VAR) {
				continue
			}
			for _, spec := range gen.Specs {
				found = append(found, messagesOf(spec, filepath.ToSlash(relative))...)
			}
		}
		return nil
	})
	require.NoError(t, err)
	return found
}

// messagesOf returns the message constants declared by one spec.
func messagesOf(spec ast.Spec, where string) []serverMessage {
	value, ok := spec.(*ast.ValueSpec)
	if !ok {
		return nil
	}
	messages := []serverMessage{}
	for index, name := range value.Names {
		if !strings.HasSuffix(name.Name, messageSuffix) || index >= len(value.Values) {
			continue
		}
		literal, ok := value.Values[index].(*ast.BasicLit)
		if !ok || literal.Kind != token.STRING {
			continue
		}
		text, err := strconv.Unquote(literal.Value)
		if err != nil {
			continue
		}
		messages = append(messages, serverMessage{where: where + ": " + name.Name, text: text})
	}
	return messages
}

// translatedMessages returns the keys of the exact-message table in the SPA.
func translatedMessages(t *testing.T) map[string]bool {
	t.Helper()
	source, err := os.ReadFile(filepath.Join(repoRoot(t), translationsFile))
	require.NoError(t, err)
	keys := map[string]bool{}
	inTable := false
	for _, line := range strings.Split(string(source), "\n") {
		if strings.HasPrefix(line, exactTableStart) {
			inTable = true
			continue
		}
		if !inTable {
			continue
		}
		if strings.HasPrefix(line, "};") {
			break
		}
		if match := keyLine.FindStringSubmatch(line); match != nil {
			keys[unescapeKey(match[1]+match[2]+match[3])] = true
		}
	}
	require.NotEmpty(t, keys, "no entries found in %s", translationsFile)
	return keys
}

// unescapeKey reverses the escapes a TypeScript string literal may use in a key.
func unescapeKey(key string) string {
	return strings.NewReplacer(`\'`, `'`, `\"`, `"`, `\\`, `\`).Replace(key)
}

func TestServerMessagesHavePolishTranslations(t *testing.T) {
	t.Parallel()
	translated := translatedMessages(t)
	missing := []string{}
	for _, message := range serverMessages(t) {
		if !translated[message.text] {
			missing = append(missing, message.where+" = "+strconv.Quote(message.text))
		}
	}
	assert.Empty(t, missing, "server messages without a Polish text in %s", translationsFile)
}
