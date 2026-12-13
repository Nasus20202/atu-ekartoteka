package database

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestOpenRejectsBadReplicaURL(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	if _, err := Open(context.Background(), Config{URL: url, ReplicaURLs: []string{"://bad url"}}); err == nil {
		t.Error("a bad replica URL must fail Open")
	}
}

func TestReaderFailedToleratesMissingLoggerAndCounter(_ *testing.T) {
	db := &DB{}
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
	db.logger = nil
	db.readerFailed(context.Background(), "reader-0", errors.New("down"))
}

func TestPoolsAndLaggingReaderSelection(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{
		URL: url, ReplicaURLs: []string{url}, MaxReplicaLag: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if pools := db.Pools(); len(pools) != 2 {
		t.Fatalf("pools = %d, want writer + replica", len(pools))
	}

	// Force the replica's cached lag past the maximum: reads go to the writer.
	reader := db.readers[0]
	reader.lagMu.Lock()
	reader.lag = 7200
	reader.lagErr = nil
	reader.lagCheckedAt = time.Now()
	reader.lagMu.Unlock()
	if got := db.Reader(context.Background()); got != Querier(db.writer) {
		t.Error("a lagging replica must not serve reads")
	}
}
