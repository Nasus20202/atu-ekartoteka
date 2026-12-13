package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

const votingMeterName = "ekartoteka.voting"

// Voting statuses in enum order, with their `status` labels.
var votingStatuses = []struct{ enum, label string }{
	{"DRAFT", "draft"},
	{"ACTIVE", "active"},
	{"CLOSED", "closed"},
	{"ARCHIVED", "archived"},
}

var votingStatusLabels = func() map[string]string {
	labels := make(map[string]string, len(votingStatuses))
	for _, status := range votingStatuses {
		labels[status.enum] = status.label
	}
	return labels
}()

const (
	votingDeletedLabel = "deleted"
	statusChangeMetric = "ekartoteka.voting.status_change"
)

// ConfirmationResult is the `result` attribute of a confirmation step.
type ConfirmationResult string

// RejectionReason is the `reason` attribute of a rejected link.
type RejectionReason string

// The results of a confirmation step.
const (
	ConfirmationRequested   ConfirmationResult = "requested"
	ConfirmationEmailFailed ConfirmationResult = "email_failed"
	ConfirmationRateLimited ConfirmationResult = "rate_limited"
	ConfirmationConfirmed   ConfirmationResult = "confirmed"
	ConfirmationRejected    ConfirmationResult = "rejected"
)

// The reasons a link is rejected.
const (
	RejectionInvalidLink  RejectionReason = "invalid_link"
	RejectionForeignLink  RejectionReason = "foreign_link"
	RejectionExpired      RejectionReason = "expired"
	RejectionClosed       RejectionReason = "closed"
	RejectionAlreadyVoted RejectionReason = "already_voted"
)

// MeetingBallotAction is the `action` attribute: added or removed.
type MeetingBallotAction string

// The meeting ballot actions.
const (
	MeetingBallotAdded   MeetingBallotAction = "added"
	MeetingBallotRemoved MeetingBallotAction = "removed"
)

// VotingMetrics counts the voting lifecycle under the ekartoteka.voting meter.
// Attributes carry no ids, names or e-mail addresses.
type VotingMetrics struct {
	statusChange, confirmation, ballot, meetingBallot metric.Float64Counter
	unknown                                           *unknownStatuses
}

// NewVotingMetrics creates the counters on provider (the global one when
// nil). The logger warns about an unknown status (a no-op logger when nil).
func NewVotingMetrics(provider metric.MeterProvider, logger *zap.Logger) *VotingMetrics {
	meter := meterOf(provider, votingMeterName)
	return &VotingMetrics{
		unknown:       newUnknownStatuses(logger),
		statusChange:  counter(meter, statusChangeMetric, "Votings created as drafts, status transitions and deletions"),
		confirmation:  counter(meter, "ekartoteka.voting.confirmation", "Steps of the emailed ballot confirmation"),
		ballot:        counter(meter, "ekartoteka.voting.ballot", "Number of ballots stored"),
		meetingBallot: counter(meter, "ekartoteka.voting.meeting_ballot", "Meeting ballots entered or removed by an admin"),
	}
}

// RecordStatusChange counts a draft created or a transition; status is the
// VotingStatus enum value (DRAFT, ACTIVE, CLOSED, ARCHIVED). Any other value
// is counted as `unknown` and warned about once.
func (m *VotingMetrics) RecordStatusChange(ctx context.Context, status string) {
	label := m.unknown.label(ctx, statusChangeMetric, votingStatusLabels, status)
	m.statusChange.Add(ctx, 1, metric.WithAttributes(attribute.String(attrStatus, label)))
}

// RecordDeletion counts a deleted draft as a status change to `deleted`.
func (m *VotingMetrics) RecordDeletion(ctx context.Context) {
	m.statusChange.Add(ctx, 1, metric.WithAttributes(attribute.String(attrStatus, votingDeletedLabel)))
}

// RecordMeetingBallot counts a meeting ballot added or removed.
func (m *VotingMetrics) RecordMeetingBallot(ctx context.Context, action MeetingBallotAction) {
	m.meetingBallot.Add(ctx, 1, metric.WithAttributes(attribute.String(attrAction, string(action))))
}

// RecordConfirmation counts one step; reason is set only with
// ConfirmationRejected ("" omits it).
func (m *VotingMetrics) RecordConfirmation(ctx context.Context, result ConfirmationResult, reason RejectionReason) {
	attributes := []attribute.KeyValue{attribute.String(attrResult, string(result))}
	if reason != "" {
		attributes = append(attributes, attribute.String(attrReason, string(reason)))
	}
	m.confirmation.Add(ctx, 1, metric.WithAttributes(attributes...))
}

// RecordBallots adds the ballots stored by a confirmation, without attributes.
func (m *VotingMetrics) RecordBallots(ctx context.Context, count int) {
	m.ballot.Add(ctx, float64(count))
}
