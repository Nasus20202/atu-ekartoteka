package telemetry

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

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
	reader, provider := newReader()
	logger, _ := bufferLogger()
	stop, err := registerDatabaseMetrics(context.Background(), provider, newFakeRowCounter().count, logger, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	got := points(t, reader, "ekartoteka.db.size")
	if len(got) != len(TrackedTables) {
		t.Fatalf("got %v", got)
	}
	for index, table := range TrackedTables {
		if v, ok := valueOf(got, attrs{"table": table}); !ok || v != float64(index) {
			t.Errorf("%s = %v", table, v)
		}
	}
	if desc := collect(t, reader)["ekartoteka.db.size"].Description; desc != "Number of rows in database tables" {
		t.Errorf("description %q", desc)
	}
}

func TestTrackedTablesOrder(t *testing.T) {
	want := "homeownersAssociation,apartment,charge,chargeNotification,payment,utilitySettlement,meterReading,annualCostSettlement,user,voting,votingBallot,votingConfirmation"
	if got := strings.Join(TrackedTables, ","); got != want {
		t.Errorf("tables %s", got)
	}
}

func TestDatabaseMetricsRefreshPeriodically(t *testing.T) {
	reader, provider := newReader()
	counter := newFakeRowCounter()
	logger, _ := bufferLogger()
	stop, _ := registerDatabaseMetrics(context.Background(), provider, counter.count, logger, testInterval)
	defer stop()

	counter.set("user", 42)
	waitForCalls(t, counter.rounds, 3)
	if v, _ := valueOf(points(t, reader, "ekartoteka.db.size"), attrs{"table": "user"}); v != 42 {
		t.Errorf("user = %v", v)
	}
}

func TestDatabaseMetricsLogFailedCountsAndKeepTheOthers(t *testing.T) {
	reader, provider := newReader()
	counter := newFakeRowCounter()
	counter.fail["charge"] = errors.New("db down")
	logger, buf := bufferLogger()
	stop, _ := registerDatabaseMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	defer stop()

	if !strings.Contains(buf.String(), `"msg":"Failed to update count for table charge"`) || !strings.Contains(buf.String(), `"error":"db down"`) {
		t.Errorf("log %s", buf.String())
	}
	got := points(t, reader, "ekartoteka.db.size")
	if _, ok := valueOf(got, attrs{"table": "charge"}); ok || len(got) != 11 {
		t.Errorf("got %v", got)
	}
}

// The old refresh ran its counts as traced work: 13 parentless spans every
// 30 seconds.
func TestGaugeRefreshesRunUntraced(t *testing.T) {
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
		if time.Now().After(deadline) {
			t.Fatal("gauge refresh loops did not tick")
		}
		time.Sleep(testInterval / 10)
	}
	stopRows()
	stopVotings()

	mu.Lock()
	defer mu.Unlock()
	if len(traced) != 0 {
		t.Errorf("traced counts: %v", traced)
	}
}
