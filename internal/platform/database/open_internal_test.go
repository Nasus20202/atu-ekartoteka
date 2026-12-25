package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbcontainer"
)

func TestOpenRejectsBadReplicaURL(t *testing.T) {
	t.Parallel()
	url, err := dbcontainer.URL(context.Background())
	require.NoError(t, err)
	_, err = Open(context.Background(), Config{URL: url, ReplicaURLs: []string{"://bad url"}})
	require.Error(t, err, "a bad replica URL must fail Open")
}

func TestReaderFailedToleratesMissingLoggerAndCounter(_ *testing.T) {
	db := &DB{}
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
	db.logger = nil
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
}

func TestPoolsAndLaggingReaderSelection(t *testing.T) {
	t.Parallel()
	url, err := dbcontainer.URL(context.Background())
	require.NoError(t, err)
	db, err := Open(context.Background(), Config{
		URL: url, ReplicaURLs: []string{url}, MaxReplicaLag: time.Hour,
	})
	require.NoError(t, err)
	defer db.Close()
	pools := db.Pools()
	require.Len(t, pools, 2, "pools = %d, want writer + replica", len(pools))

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
