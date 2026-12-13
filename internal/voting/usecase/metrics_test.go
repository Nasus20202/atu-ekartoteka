package usecase_test

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"testing"
	"time"

	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"

	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	"github.com/nasus20202/atu-ekartoteka/internal/voting"
	votingstore "github.com/nasus20202/atu-ekartoteka/internal/voting/store"
	"github.com/nasus20202/atu-ekartoteka/internal/voting/usecase"

	"github.com/stretchr/testify/assert"
)

// metricRecorder wires a real VotingMetrics on a manual reader.
func metricRecorder(t *testing.T) (*sdkmetric.ManualReader, *telemetry.VotingMetrics) {
	t.Helper()
	reader := sdkmetric.NewManualReader()
	provider := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	return reader, telemetry.NewVotingMetrics(provider, nil)
}

func metricValue(t *testing.T, reader *sdkmetric.ManualReader, name string, attrs map[string]string) float64 {
	t.Helper()
	var data metricdata.ResourceMetrics
	err := reader.Collect(context.Background(), &data)
	require.NoError(t, err)
	for _, scope := range data.ScopeMetrics {
		for _, metric := range scope.Metrics {
			if metric.Name != name {
				continue
			}
			sum, ok := metric.Data.(metricdata.Sum[float64])
			require.True(t, ok, "%s: unexpected data %T", name, metric.Data)
			for _, point := range sum.DataPoints {
				pairs := []string{}
				for _, kv := range point.Attributes.ToSlice() {
					pairs = append(pairs, string(kv.Key)+"="+kv.Value.String())
				}
				sort.Strings(pairs)
				got := map[string]string{}
				for _, pair := range pairs {
					key, value, _ := strings.Cut(pair, "=")
					got[key] = value
				}
				if len(got) == len(attrs) {
					match := true
					for key, value := range attrs {
						if got[key] != value {
							match = false
						}
					}
					if match {
						return point.Value
					}
				}
			}
		}
	}
	return 0
}

func TestVotingMetricsRecorded(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	reader, metrics := metricRecorder(t)
	answers := json.RawMessage(`{"a1":{"q1":"FOR"}}`)
	token, err := voting.GenerateConfirmationToken()
	require.NoError(t, err)
	pending := func(owner string, expires time.Time) *votingstore.Confirmation {
		return &votingstore.Confirmation{
			ID: "c1", VotingID: "v1", UserID: owner,
			Answers:   voting.BallotAnswers{"a1": {"q1": voting.ChoiceFor}},
			ExpiresAt: expires,
		}
	}
	withMetrics := func(store *fakeStore, approved bool) (*usecase.Service, *fakeMailer) {
		svc, mailer := service(store, approved)
		svc.Metrics = metrics
		return svc, mailer
	}
	check := func(name string, attrs map[string]string, want float64) {
		t.Helper()
		got := metricValue(t, reader, name, attrs)
		assert.InDelta(t, want, got, 1e-9, "%s %v = %v, want %v", name, attrs, got, want)
	}

	// Lifecycle: draft created, published, deleted draft, meeting ballots.
	raw := map[string]any{
		"hoaId": "h1", "title": "Tytuł",
		"questions": []any{map[string]any{"text": "Pytanie"}},
	}
	svc, _ := withMetrics(&fakeStore{voting: adminVoting(voting.StatusDraft, nil), changeOK: true, deleteOK: true}, true)
	result := svc.CreateVoting(ctx, raw, now)
	require.True(t, result.OK, "create = %+v", result)
	check("ekartoteka.voting.status_change", map[string]string{"status": "draft"}, 1)
	result2 := svc.ChangeStatus(ctx, "v1", "ACTIVE", now)
	require.True(t, result2.OK, "change = %+v", result2)
	check("ekartoteka.voting.status_change", map[string]string{"status": "active"}, 1)
	result = svc.DeleteVoting(ctx, "v1")
	require.True(t, result.OK, "delete = %+v", result)
	check("ekartoteka.voting.status_change", map[string]string{"status": "deleted"}, 1)
	result = svc.AddMeetingBallot(ctx, "v1", "a1", map[string]any{"q1": "FOR"}, now)
	require.True(t, result.OK, "meeting ballot = %+v", result)
	check("ekartoteka.voting.meeting_ballot", map[string]string{"action": "added"}, 1)
	result = svc.RemoveMeetingBallot(ctx, "v1", "b1")
	require.True(t, result.OK, "remove meeting ballot = %+v", result)
	check("ekartoteka.voting.meeting_ballot", map[string]string{"action": "removed"}, 1)

	// Confirmation requested, rate limited, and e-mail failed.
	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable()}, true)
	confirmationResult := svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	require.True(t, confirmationResult.OK, "request = %+v", confirmationResult)
	check("ekartoteka.voting.confirmation", map[string]string{"result": "requested"}, 1)

	recent := now.Add(-time.Minute)
	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable(), recent: &recent}, true)
	confirmationResult = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	require.False(t, confirmationResult.OK, "rate limited request must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "rate_limited"}, 1)

	svc, mailer := withMetrics(&fakeStore{tenant: openVoting(true), votable: votable()}, true)
	mailer.fail = true
	confirmationResult = svc.RequestConfirmation(ctx, "u", "v1", answers, now)
	require.False(t, confirmationResult.OK, "failed e-mail request must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "email_failed"}, 1)

	// Confirmed with its ballots; refusals counted with their reasons.
	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable(),
		pending: pending("u", now.Add(15*time.Minute)), castCount: 1}, true)
	confirmResult := svc.ConfirmVote(ctx, "u", token, true, now)
	require.True(t, confirmResult.OK, "confirm = %+v", confirmResult)
	check("ekartoteka.voting.confirmation", map[string]string{"result": "confirmed"}, 1)
	check("ekartoteka.voting.ballot", map[string]string{}, 1)

	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable(),
		pending: pending("other", now.Add(15*time.Minute)), castCount: 1}, true)
	confirmResult = svc.ConfirmVote(ctx, "u", token, true, now)
	require.False(t, confirmResult.OK, "foreign link must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "rejected", "reason": "foreign_link"}, 1)

	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable(),
		pending: pending("u", now.Add(-time.Minute)), castCount: 1}, true)
	linkResult := svc.ResolveLink(ctx, "u", token, now)
	require.False(t, linkResult.OK, "expired link must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "rejected", "reason": "expired"}, 1)

	closed := openVoting(true)
	closed.Status = voting.StatusClosed
	svc, _ = withMetrics(&fakeStore{tenant: closed, votable: votable(),
		pending: pending("u", now.Add(15*time.Minute)), castCount: 1}, true)
	linkResult = svc.ResolveLink(ctx, "u", token, now)
	require.False(t, linkResult.OK, "closed voting link must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "rejected", "reason": "closed"}, 1)

	svc, _ = withMetrics(&fakeStore{tenant: openVoting(true), votable: votable(),
		pending: pending("u", now.Add(15*time.Minute)), castCount: 1}, true)
	confirmResult = svc.ConfirmVote(ctx, "u", "not-a-token", true, now)
	require.False(t, confirmResult.OK, "malformed token must fail")
	check("ekartoteka.voting.confirmation", map[string]string{"result": "rejected", "reason": "invalid_link"}, 1)
}
