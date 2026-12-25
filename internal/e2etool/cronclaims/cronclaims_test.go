package cronclaims

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"

	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

func run(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	err := Run(args, &out)
	require.NoError(t, err, "%v: %v", args, err)
	var result map[string]any
	err = json.Unmarshal(out.Bytes(), &result)
	require.NoError(t, err)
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
	assert.Len(t, claimed, 5, "claimed = %v", claimed)
	assert.Equal(t, 1, wins, "claimed = %v", claimed)
	assert.Equal(t, false, run(t, "should-run", "k")["allowed"], "should-run")
	assert.Equal(t, true, run(t, "should-run", "fresh")["allowed"], "should-run")
	assert.InDelta(t, float64(7*24*60*60*1000), run(t, "retention")["retentionMs"], 1e-9, "retention")

	executions := run(t, "schedule", "job", "2", "1500")["executions"].(float64)
	var stored int
	err := db.DB.Writer().QueryRow(context.Background(), `SELECT count(*) FROM "CronRun" WHERE "key" LIKE 'job:%'`).Scan(&stored)
	require.NoError(t, err)
	assert.GreaterOrEqual(t, executions, float64(1), "executions=%v stored=%d", executions, stored)
	// Every execution holds its claim row, so a run executed twice would leave
	// fewer rows than executions. Stopping the schedulers can commit a claim
	// whose callback never runs, leaving up to one extra row per replica (2
	// here); the E2E spec asserts the same bounded invariant.
	assert.GreaterOrEqual(t, stored, int(executions), "executions=%v stored=%d", executions, stored)
	assert.LessOrEqual(t, stored, int(executions)+2, "executions=%v stored=%d", executions, stored)

	for _, args := range [][]string{{}, {"claim", "k"}, {"claim", "k", "x"}, {"schedule", "j", "1", "0"}, {"nope"}} {
		err := Run(args, &bytes.Buffer{})
		require.Error(t, err, "%v was accepted", args)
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
		err := Run(args, &out)
		require.Error(t, err, "Run(%v) succeeded, want usage error", args)
	}
}
