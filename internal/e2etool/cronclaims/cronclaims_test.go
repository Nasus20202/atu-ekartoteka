package cronclaims

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func run(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := Run(args, &out); err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	var result map[string]any
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestCommands(t *testing.T) {
	db := dbtest.New(t)
	t.Setenv("DATABASE_URL", db.URL)

	claimed, _ := run(t, "claim", "k", "5")["claimed"].([]any)
	wins := 0
	for _, won := range claimed {
		if won == true {
			wins++
		}
	}
	if len(claimed) != 5 || wins != 1 {
		t.Errorf("claimed = %v", claimed)
	}
	if run(t, "should-run", "k")["allowed"] != false || run(t, "should-run", "fresh")["allowed"] != true {
		t.Error("should-run")
	}
	if run(t, "retention")["retentionMs"] != float64(7*24*60*60*1000) {
		t.Error("retention")
	}

	executions := run(t, "schedule", "job", "2", "1500")["executions"].(float64)
	var stored int
	if err := db.DB.Writer().QueryRow(context.Background(), `SELECT count(*) FROM "CronRun" WHERE "key" LIKE 'job:%'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if executions < 1 || int(executions) != stored {
		t.Errorf("executions=%v stored=%d", executions, stored)
	}

	for _, args := range [][]string{{}, {"claim", "k"}, {"claim", "k", "x"}, {"schedule", "j", "1", "0"}, {"nope"}} {
		if err := Run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("%v was accepted", args)
		}
	}
}

func TestUsageErrors(t *testing.T) {
	db := dbtest.New(t)
	t.Setenv("DATABASE_URL", db.URL)
	var out bytes.Buffer
	for _, args := range [][]string{
		nil,
		{"bogus"},
		{"claim", "key"},
		{"claim", "key", "zero"},
		{"claim", "key", "0"},
		{"claim", "key", "-2"},
		{"schedule", "job", "1", "soon"},
		{"schedule", "job", "1", "0"},
		{"schedule", "job", "zero", "100"},
		{"should-run"},
	} {
		out.Reset()
		if err := Run(args, &out); err == nil {
			t.Errorf("Run(%v) succeeded, want usage error", args)
		}
	}
}
