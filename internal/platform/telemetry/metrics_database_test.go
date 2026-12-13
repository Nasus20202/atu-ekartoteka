package telemetry

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry/untraced"
)

type fakeRowCounter struct {
	mu     sync.Mutex
	counts map[string]int64
	fail   map[string]error
	calls  int
}

func newFakeRowCounter() *fakeRowCounter {
	counts := map[string]int64{}
	for index, table := range TrackedTables {
		counts[table] = int64(index)
	}
	return &fakeRowCounter{counts: counts, fail: map[string]error{}}
}

func (f *fakeRowCounter) count(_ context.Context, table string) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if table == TrackedTables[0] {
		f.calls++
	}
	if err := f.fail[table]; err != nil {
		return 0, err
	}
	return f.counts[table], nil
}

func (f *fakeRowCounter) set(table string, rows int64) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts[table] = rows
}

func (f *fakeRowCounter) rounds() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func TestDatabaseMetricsObserveEveryTable(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	logger, _ := bufferLogger()
	stop, err := registerDatabaseMetrics(context.Background(), provider, newFakeRowCounter().count, logger, time.Hour)
	require.NoError(t, err)
	defer stop()

	got := points(t, reader, "ekartoteka.db.size")
	require.Equal(t, len(TrackedTables), len(got), "got %v", got)
	for index, table := range TrackedTables {
		v, ok := valueOf(got, attrs{"table": table})
		assert.True(t, ok, "%s = %v", table, v)
		assert.Equal(t, float64(index), v, "%s = %v", table, v)
	}
	desc := collect(t, reader)["ekartoteka.db.size"].Description
	assert.Equal(t, "Number of rows in database tables", desc, "description %q", desc)
}

func TestTrackedTablesOrder(t *testing.T) {
	t.Parallel()
	want := "homeownersAssociation,apartment,charge,chargeNotification,payment,utilitySettlement,meterReading,annualCostSettlement,user,voting,votingBallot,votingConfirmation"
	got := strings.Join(TrackedTables, ",")
	assert.Equal(t, want, got, "tables %s", got)
}

func TestDatabaseMetricsRefreshPeriodically(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := newFakeRowCounter()
	logger, _ := bufferLogger()
	stop, _ := registerDatabaseMetrics(context.Background(), provider, counter.count, logger, testInterval)
	defer stop()

	counter.set("user", 42)
	waitForCalls(t, counter.rounds, 3)
	v, _ := valueOf(points(t, reader, "ekartoteka.db.size"), attrs{"table": "user"})
	assert.Equal(t, float64(42), v, "user = %v", v)
}

func TestDatabaseMetricsLogFailedCountsAndKeepTheOthers(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := newFakeRowCounter()
	counter.fail["charge"] = errors.New("db down")
	logger, buf := bufferLogger()
	stop, _ := registerDatabaseMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	defer stop()

	assert.True(t, strings.Contains(buf.String(), `"msg":"Failed to update count for table charge"`), "log %s", buf.String())
	assert.True(t, strings.Contains(buf.String(), `"error":"db down"`), "log %s", buf.String())
	got := points(t, reader, "ekartoteka.db.size")
	_, ok := valueOf(got, attrs{"table": "charge"})
	assert.False(t, ok, "got %v", got)
	assert.Equal(t, 11, len(got), "got %v", got)
}

// The old refresh ran its counts as traced work: 13 parentless spans every
// 30 seconds.
func TestGaugeRefreshesRunUntraced(t *testing.T) {
	t.Parallel()
	_, provider := newReader()
	logger, _ := bufferLogger()
	var mu sync.Mutex
	var traced []string
	calls := 0
	countRows := func(ctx context.Context, table string) (int64, error) {
		mu.Lock()
		calls++
		if !untraced.Is(ctx) {
			traced = append(traced, table)
		}
		mu.Unlock()
		return 1, nil
	}
	countVotings := func(ctx context.Context) (map[string]int64, error) {
		mu.Lock()
		calls++
		if !untraced.Is(ctx) {
			traced = append(traced, "votings")
		}
		mu.Unlock()
		return map[string]int64{}, nil
	}
	stopRows, _ := registerDatabaseMetrics(context.Background(), provider, countRows, logger, testInterval)
	stopVotings, _ := registerVotingCountMetrics(context.Background(), provider, countVotings, logger, testInterval)
	// Poll until both refresh loops have ticked at least twice instead of
	// sleeping a fixed span that load can invalidate.
	deadline := time.Now().Add(30 * time.Second)
	for {
		mu.Lock()
		ticked := calls >= 4
		mu.Unlock()
		if ticked {
			break
		}
		require.False(t, time.Now().After(deadline), "gauge refresh loops did not tick")
		time.Sleep(testInterval / 10)
	}
	stopRows()
	stopVotings()

	mu.Lock()
	defer mu.Unlock()
	assert.Equal(t, 0, len(traced), "traced counts: %v", traced)
}
