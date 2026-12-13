package cron

import (
	"context"
	"strings"
	"sync"
	"time"
)

// fakeRunStore is an in-memory CronRun table with the database's uniqueness
// semantics: the existence check and the insert are one step under the lock.
type fakeRunStore struct {
	mu       sync.Mutex
	rows     map[string]time.Time
	claimErr error
	pruneErr error
}

func newFakeRunStore() *fakeRunStore {
	return &fakeRunStore{rows: map[string]time.Time{}}
}

func (f *fakeRunStore) ClaimCronRun(_ context.Context, key string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.claimErr != nil {
		return 0, f.claimErr
	}
	if _, exists := f.rows[key]; exists {
		return 0, nil
	}
	f.rows[key] = time.Now()
	return 1, nil
}

func (f *fakeRunStore) PruneCronRuns(_ context.Context, before time.Time) (int64, error) {
	if f.pruneErr != nil {
		return 0, f.pruneErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	var deleted int64
	for key, claimedAt := range f.rows {
		if claimedAt.Before(before) {
			delete(f.rows, key)
			deleted++
		}
	}
	return deleted, nil
}

func (f *fakeRunStore) countPrefix(prefix string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for key := range f.rows {
		if strings.HasPrefix(key, prefix) {
			n++
		}
	}
	return n
}
