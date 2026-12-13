package emailpreview

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunPrintsMessage(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	var out bytes.Buffer
	if err := Run([]string{"verification", `{"token":"token","name":"Anna Nowak"}`}, &out); err != nil {
		t.Fatal(err)
	}
	var got struct{ Subject, HTML, Text string }
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Subject != "Potwierdź swój adres email" || !strings.Contains(got.HTML, "verify-email?token=token") || !strings.Contains(got.Text, "Witaj Anna Nowak!") {
		t.Errorf("unexpected output %s", out.String())
	}
	if strings.Contains(out.String(), `\u003c`) {
		t.Error("HTML was escaped by the JSON encoder")
	}
}

func TestRunDefaultsArgumentsToEmptyObject(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"accountApproved"}, &out); err != nil {
		t.Fatal(err)
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	for _, args := range [][]string{nil, {"nope"}, {"verification", "{"}, {"a", "b", "c"}} {
		if err := Run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("Run(%q) succeeded", args)
		}
	}
}

func TestRunAllWritesEverySample(t *testing.T) {
	t.Setenv("APP_URL", "https://ekartoteka.example.com")
	dir := filepath.Join(t.TempDir(), "preview")
	var out bytes.Buffer
	if err := Run([]string{"--all", dir}, &out); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 2*len(samples) {
		t.Fatalf("entries = %d, err = %v", len(entries), err)
	}
	html, err := os.ReadFile(filepath.Join(dir, "vote-confirmation.html"))
	if err != nil || !strings.Contains(string(html), "ul. Testowa 11/2") || !strings.HasPrefix(string(html), "<!DOCTYPE") {
		t.Errorf("vote-confirmation.html: %v", err)
	}
	text, err := os.ReadFile(filepath.Join(dir, "verification-email.txt"))
	if err != nil || !strings.Contains(string(text), "Witaj Anna Nowak!") {
		t.Errorf("verification-email.txt: %v", err)
	}
	if !strings.Contains(out.String(), "wrote 7 messages") {
		t.Errorf("output = %q", out.String())
	}
}

func TestRunAllNeedsADirectory(t *testing.T) {
	if err := Run([]string{"--all"}, &bytes.Buffer{}); err == nil {
		t.Error("--all without a directory succeeded")
	}
}
