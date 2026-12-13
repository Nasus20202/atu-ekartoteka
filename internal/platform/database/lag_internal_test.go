package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLagSecondsOnPrimaryAndCache(t *testing.T) {
	t.Parallel()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{URL: url})
	require.NoError(t, err)
	defer db.Close()

	lag, err := db.writer.lagSeconds(context.Background())
	require.NoError(t, err, "lag: %v", err)
	assert.InDelta(t, float64(0), lag, 1e-9, "primary lag = %v, want 0 (null timestamp)", lag)
	lag2, err := db.writer.lagSeconds(context.Background())
	require.NoError(t, err, "cached lag = %v %v", lag2, err)
	assert.InDelta(t, lag, lag2, 1e-9, "cached lag = %v %v", lag2, err)
	assert.False(t, db.writer.lagExceeded(context.Background(), 0), "zero max lag must never report exceeded")
	assert.False(t, db.writer.lagExceeded(context.Background(), time.Hour), "zero lag must not exceed one hour")
}

func TestLagSecondsErrorPath(t *testing.T) {
	t.Parallel()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{URL: url})
	require.NoError(t, err)
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = db.writer.lagSeconds(ctx)
	require.Error(t, err, "cancelled context must fail the lag query")
	assert.True(t, db.writer.lagExceeded(ctx, time.Second), "a failed lag query must report exceeded")
}
