package database

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLagSecondsOnPrimaryAndCache(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{URL: url})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	lag, err := db.writer.lagSeconds(context.Background())
	if err != nil {
		t.Fatalf("lag: %v", err)
	}
	if lag != 0 {
		t.Errorf("primary lag = %v, want 0 (null timestamp)", lag)
	}
	lag2, err := db.writer.lagSeconds(context.Background())
	if err != nil || lag2 != lag {
		t.Errorf("cached lag = %v %v", lag2, err)
	}
	if db.writer.lagExceeded(context.Background(), 0) {
		t.Error("zero max lag must never report exceeded")
	}
	if db.writer.lagExceeded(context.Background(), time.Hour) {
		t.Error("zero lag must not exceed one hour")
	}
}

func TestLagSecondsErrorPath(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	db, err := Open(context.Background(), Config{URL: url})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := db.writer.lagSeconds(ctx); err == nil {
		t.Error("cancelled context must fail the lag query")
	}
	if !db.writer.lagExceeded(ctx, time.Second) {
		t.Error("a failed lag query must report exceeded")
	}
}
