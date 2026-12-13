// Package logtest captures what the application logs during a test.
package logtest

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"go.uber.org/zap/zapcore"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

// Capture collects the JSON lines logged while a test runs.
type Capture struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

// Start redirects the log output to a buffer until the test ends. Tests that
// capture logs must not run in parallel with each other.
func Start(t testing.TB) *Capture {
	t.Helper()
	capture := &Capture{}
	restoreOutput := logging.SetOutput(capture)
	restoreLevel := logging.SetLevel(zapcore.DebugLevel)
	t.Cleanup(func() {
		restoreLevel()
		restoreOutput()
	})
	return capture
}

// Write implements io.Writer.
func (c *Capture) Write(line []byte) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.Write(line)
}

// String returns everything logged so far.
func (c *Capture) String() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.buf.String()
}

// Entries returns the logged lines as decoded JSON objects.
func (c *Capture) Entries(t testing.TB) []map[string]any {
	t.Helper()
	entries := []map[string]any{}
	for line := range strings.SplitSeq(strings.TrimSpace(c.String()), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		err := json.Unmarshal([]byte(line), &entry)
		require.NoError(t, err, "log line is not JSON: %q: %v", line, err)
		entries = append(entries, entry)
	}
	return entries
}

// Find returns the entries with the given message.
func (c *Capture) Find(t testing.TB, msg string) []map[string]any {
	t.Helper()
	found := []map[string]any{}
	for _, entry := range c.Entries(t) {
		if entry["msg"] == msg {
			found = append(found, entry)
		}
	}
	return found
}
