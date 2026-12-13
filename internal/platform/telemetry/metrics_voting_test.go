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
)

func TestVotingStatusChanges(t *testing.T) {
	t.Parallel()
	for _, status := range votingStatuses {
		reader, provider := newReader()
		NewVotingMetrics(provider, nil).RecordStatusChange(context.Background(), status.enum)
		v, ok := valueOf(points(t, reader, "ekartoteka.voting.status_change"), attrs{"status": status.label})
		assert.True(t, ok, "%s as %s", status.enum, status.label)
		assert.Equal(t, float64(1), v, "%s as %s", status.enum, status.label)
	}
}

func TestVotingConfirmationsDeletionMeetingBallotsBallots(t *testing.T) {
	t.Parallel()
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
		v, ok := valueOf(points(t, reader, check.name), check.attrs)
		assert.True(t, ok, "%s %v = %v", check.name, check.attrs, v)
		assert.Equal(t, check.want, v, "%s %v = %v", check.name, check.attrs, v)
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
		require.False(t, time.Now().After(deadline), "refresh did not run %d times", atLeast)
		time.Sleep(time.Millisecond)
	}
}

func TestVotingCountObservesEveryStatusZeroIncluded(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, _ := bufferLogger()
	stop, err := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	require.NoError(t, err)
	defer stop()

	got := points(t, reader, "ekartoteka.voting.count")
	want := map[string]float64{"draft": 1, "active": 2, "closed": 0, "archived": 4}
	require.Equal(t, len(want), len(got), "got %v", got)
	for status, value := range want {
		v, ok := valueOf(got, attrs{"status": status})
		assert.True(t, ok, "%s = %v", status, v)
		assert.Equal(t, value, v, "%s = %v", status, v)
	}
	desc := collect(t, reader)["ekartoteka.voting.count"].Description
	assert.Equal(t, "Number of votings per status", desc, "description %q", desc)
}

func TestVotingCountRefreshes(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, _ := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, testInterval)
	defer stop()

	counter.set(map[string]int64{"DRAFT": 1, "ACTIVE": 7}, nil)
	waitForCalls(t, counter.callCount, 3)
	v, _ := valueOf(points(t, reader, "ekartoteka.voting.count"), attrs{"status": "active"})
	assert.Equal(t, float64(7), v, "active = %v", v)
}

func TestVotingCountReportsNothingUntilACountSucceeds(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := &fakeVotingCounter{err: errors.New("db down")}
	logger, buf := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, time.Hour)
	defer stop()

	got := points(t, reader, "ekartoteka.voting.count")
	assert.Equal(t, 0, len(got), "got %v", got)
	assert.True(t, strings.Contains(buf.String(), `"msg":"Failed to update voting counts"`), "log %s", buf.String())
	assert.True(t, strings.Contains(buf.String(), `"error":"db down"`), "log %s", buf.String())
}

func TestVotingCountKeepsTheLastGoodCount(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	counter := &fakeVotingCounter{counts: votingCounts}
	logger, buf := bufferLogger()
	stop, _ := registerVotingCountMetrics(context.Background(), provider, counter.count, logger, testInterval)

	counter.set(nil, errors.New("db down"))
	waitForCalls(t, counter.callCount, 2)
	defer stop()
	v, _ := valueOf(points(t, reader, "ekartoteka.voting.count"), attrs{"status": "active"})
	assert.Equal(t, float64(2), v, "active = %v", v)
	assert.True(t, strings.Contains(buf.String(), "Failed to update voting counts"), "failure logged")
}
