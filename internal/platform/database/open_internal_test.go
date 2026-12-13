package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"
)

func TestOpenRejectsBadReplicaURL(t *testing.T) {
	t.Parallel()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	_, err := Open(context.Background(), Config{URL: url, ReplicaURLs: []string{"://bad url"}})
	assert.NotNil(t, err, "a bad replica URL must fail Open")
}

func TestReaderFailedToleratesMissingLoggerAndCounter(_ *testing.T) {
	db := &DB{}
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
	db.logger = nil
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
}

func TestPoolsAndLaggingReaderSelection(t *testing.T) {
	t.Parallel()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{
		URL: url, ReplicaURLs: []string{url}, MaxReplicaLag: time.Hour,
	})
	require.NoError(t, err)
	defer db.Close()
	pools := db.Pools()
	require.Equal(t, 2, len(pools), "pools = %d, want writer + replica", len(pools))

	// Force the replica's cached lag past the maximum: reads go to the writer.
	reader := db.readers[0]
	reader.lagMu.Lock()
	reader.lag = 7200
	reader.lagErr = nil
	reader.lagCheckedAt = time.Now()
	reader.lagMu.Unlock()
	got := db.Reader(context.Background())
	assert.Equal(t, Querier(db.writer), got, "a lagging replica must not serve reads")
}
