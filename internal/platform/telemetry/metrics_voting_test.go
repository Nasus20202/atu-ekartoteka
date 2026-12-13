package telemetry

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestVotingStatusChanges(t *testing.T) {
	for _, status := range votingStatuses {
		reader, provider := newReader()
		NewVotingMetrics(provider, nil).RecordStatusChange(context.Background(), status.enum)
		if v, ok := valueOf(points(t, reader, "ekartoteka.voting.status_change"), attrs{"status": status.label}); !ok || v != 1 {
			t.Errorf("%s as %s", status.enum, status.label)
		}
	}
}

func TestVotingConfirmationsDeletionMeetingBallotsBallots(t *testing.T) {
	reader, provider := newReader()
	m := NewVotingMetrics(provider, nil)
	ctx := context.Background()
	m.RecordConfirmation(ctx, ConfirmationRequested, "")
	m.RecordConfirmation(ctx, ConfirmationConfirmed, "")
	m.RecordConfirmation(ctx, ConfirmationRejected, RejectionAlreadyVoted)
	m.RecordDeletion(ctx)
	m.RecordMeetingBallot(ctx, MeetingBallotAdded)
	m.RecordMeetingBallot(ctx, MeetingBallotRemoved)
	m.RecordBallots(ctx, 3)

	checks := []struct {
		name  string
		attrs attrs
		want  float64
	}{
		{"ekartoteka.voting.confirmation", attrs{"result": "requested"}, 1},
		{"ekartoteka.voting.confirmation", attrs{"result": "confirmed"}, 1},
		{"ekartoteka.voting.confirmation", attrs{"result": "rejected", "reason": "already_voted"}, 1},
		{"ekartoteka.voting.status_change", attrs{"status": "deleted"}, 1},
		{"ekartoteka.voting.meeting_ballot", attrs{"action": "added"}, 1},
		{"ekartoteka.voting.meeting_ballot", attrs{"action": "removed"}, 1},
		{"ekartoteka.voting.ballot", attrs{}, 3},
	}
	for _, check := range checks {
		if v, ok := valueOf(points(t, reader, check.name), check.attrs); !ok || v != check.want {
			t.Errorf("%s %v = %v", check.name, check.attrs, v)
		}
	}
}

type fakeVotingCounter struct {
	mu     sync.Mutex
	counts map[string]int64
	err    error
	calls  int
}

func (f *fakeVotingCounter) set(counts map[string]int64, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.counts, f.err = counts, err
}

func (f *fakeVotingCounter) count(context.Context) (map[string]int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	return f.counts, f.err
}

func (f *fakeVotingCounter) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

var votingCounts = map[string]int64{"DRAFT": 1, "ACTIVE": 2, "ARCHIVED": 4}

const testInterval = 20 * time.Millisecond

func waitForCalls(t *testing.T, calls func() int, atLeast int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for calls() < atLeast {
		if time.Now().After(deadline) {
			t.Fatalf("refresh did not run %d times", atLeast)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestVotingCountObservesEveryStatusZeroIncluded(t *testing.T) {
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, _ := bufferLogger()
	stop, err := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	got := points(t, reader, "ekartoteka.voting.count")
	want := map[string]float64{"draft": 1, "active": 2, "closed": 0, "archived": 4}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for status, value := range want {
		if v, ok := valueOf(got, attrs{"status": status}); !ok || v != value {
			t.Errorf("%s = %v", status, v)
		}
	}
	if desc := collect(t, reader)["ekartoteka.voting.count"].Description; desc != "Number of votings per status" {
		t.Errorf("description %q", desc)
	}
}

func TestVotingCountRefreshes(t *testing.T) {
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, _ := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, testInterval)
	defer stop()

	counter.set(map[string]int64{"DRAFT": 1, "ACTIVE": 7}, nil)
	waitForCalls(t, counter.callCount, 3)
	if v, _ := valueOf(points(t, reader, "ekartoteka.voting.count"), attrs{"status": "active"}); v != 7 {
		t.Errorf("active = %v", v)
	}
}

func TestVotingCountReportsNothingUntilACountSucceeds(t *testing.T) {
	reader, provider := newReader()
	counter := &fakeVotingCounter{err: errors.New("db down")}
	logger, buf := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	defer stop()

	if got := points(t, reader, "ekartoteka.voting.count"); len(got) != 0 {
		t.Errorf("got %v", got)
	}
	if !strings.Contains(buf.String(), `"msg":"Failed to update voting counts"`) || !strings.Contains(buf.String(), `"error":"db down"`) {
		t.Errorf("log %s", buf.String())
	}
}

func TestVotingCountKeepsTheLastGoodCount(t *testing.T) {
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, buf := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, testInterval)

	counter.set(nil, errors.New("db down"))
	waitForCalls(t, counter.callCount, 2)
	defer stop()
	if v, _ := valueOf(points(t, reader, "ekartoteka.voting.count"), attrs{"status": "active"}); v != 2 {
		t.Errorf("active = %v", v)
	}
	if !strings.Contains(buf.String(), "Failed to update voting counts") {
		t.Error("failure logged")
	}
}
