package emailpreview

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/stretchr/testify/require"
)

func TestRunPrintsMessage(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	var out bytes.Buffer
	err := Run([]string{"verification", `{"token":"token","name":"Anna Nowak"}`}, &out)
	require.NoError(t, err)
	var got struct{ Subject, HTML, Text string }
	err = json.Unmarshal(out.Bytes(), &got)
	require.NoError(t, err)
	assert.Equal(t, "Potwierdź swój adres email", got.Subject, "unexpected output %s", out.String())
	assert.True(t, strings.Contains(got.HTML, "verify-email?token=token"), "unexpected output %s", out.String())
	assert.True(t, strings.Contains(got.Text, "Witaj Anna Nowak!"), "unexpected output %s", out.String())
	assert.False(t, strings.Contains(out.String(), `\u003c`), "HTML was escaped by the JSON encoder")
}

func TestRunDefaultsArgumentsToEmptyObject(t *testing.T) {
	var out bytes.Buffer
	err := Run([]string{"accountApproved"}, &out)
	require.NoError(t, err)
}

func TestRunRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"verification", "{"}, {"a", "b", "c"}} {
		err := Run(args, &bytes.Buffer{})
		assert.NotNil(t, err, "Run(%q) succeeded", args)
	}
}

func TestRunAllWritesEverySample(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	dir := filepath.Join(t.TempDir(), "preview")
	var out bytes.Buffer
	err := Run([]string{"--all", dir}, &out)
	require.NoError(t, err)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err, "entries = %d, err = %v", len(entries), err)
	require.Equal(t, 2*len(samples), len(entries), "entries = %d, err = %v", len(entries), err)
	html, err := os.ReadFile(filepath.Join(dir, "vote-confirmation.html"))
	assert.NoError(t, err, "vote-confirmation.html: %v", err)
	assert.True(t, strings.Contains(string(html), "ul. Testowa 11/2"), "vote-confirmation.html: %v", err)
	assert.True(t, strings.HasPrefix(string(html), "<!DOCTYPE"), "vote-confirmation.html: %v", err)
	text, err := os.ReadFile(filepath.Join(dir, "verification-email.txt"))
	assert.NoError(t, err, "verification-email.txt: %v", err)
	assert.True(t, strings.Contains(string(text), "Witaj Anna Nowak!"), "verification-email.txt: %v", err)
	assert.True(t, strings.Contains(out.String(), "wrote 7 messages"), "output = %q", out.String())
}

func TestRunAllNeedsADirectory(t *testing.T) {
	err := Run([]string{"--all"}, &bytes.Buffer{})
	assert.NotNil(t, err, "--all without a directory succeeded")
}
