package telemetry

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

type attrs = map[string]string

func TestAuthMetricsLogin(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	m := NewAuthMetrics(provider, nil)
	ctx := context.Background()

	m.RecordLogin(ctx, ProviderCredentials, AuthFailure, ReasonUserNotFound)
	m.RecordLogin(ctx, ProviderGoogle, AuthSuccess, "")

	got := points(t, reader, "ekartoteka.auth.login")
	v, ok := valueOf(got, attrs{"provider": "credentials", "result": "failure", "reason": "user_not_found"})
	assert.True(t, ok, "failure with reason: %v", got)
	assert.InDelta(t, float64(1), v, 1e-9, "failure with reason: %v", got)
	v, ok = valueOf(got, attrs{"provider": "google", "result": "success"})
	assert.True(t, ok, "success without reason: %v", got)
	assert.InDelta(t, float64(1), v, 1e-9, "success without reason: %v", got)
}

func TestAuthMetricsRegistrationResetVerification(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	m := NewAuthMetrics(provider, nil)
	ctx := context.Background()

	m.RecordRegistration(ctx, ProviderCredentials, AuthSuccess)
	m.RecordPasswordReset(ctx, AuthFailure)
	m.RecordEmailVerification(ctx, AuthSuccess)

	checks := []struct {
		name  string
		attrs attrs
	}{
		{"ekartoteka.auth.registration", attrs{"provider": "credentials", "result": "success"}},
		{"ekartoteka.auth.password_reset", attrs{"result": "failure"}},
		{"ekartoteka.auth.email_verification", attrs{"result": "success"}},
	}
	for _, check := range checks {
		v, ok := valueOf(points(t, reader, check.name), check.attrs)
		assert.True(t, ok, "%s %v missing", check.name, check.attrs)
		assert.InDelta(t, float64(1), v, 1e-9, "%s %v missing", check.name, check.attrs)
	}
}

func TestAuthMetricsInvitesCountEachResultAboveZero(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordInvites(context.Background(), InviteCounts{Success: 3, EmailFailed: 1, Skipped: 0, Failure: 2})

	got := points(t, reader, "ekartoteka.auth.invite")
	want := []point{
		{attrs{"result": "email_failed"}, 1},
		{attrs{"result": "failure"}, 2},
		{attrs{"result": "success"}, 3},
	}
	require.Len(t, got, len(want), "got %v", got)
	for i := range want {
		assert.Equal(t, key(want[i].attributes), key(got[i].attributes), "point %d: %v, want %v", i, got[i], want[i])
		assert.InDelta(t, want[i].value, got[i].value, 1e-9, "point %d: %v, want %v", i, got[i], want[i])
	}
}

func TestAuthMetricsAccountChanges(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	m := NewAuthMetrics(provider, nil)
	m.RecordAccountStatusChange(context.Background(), "APPROVED")
	m.RecordAssignments(context.Background(), AssignmentCounts{Success: 2, Skipped: 0, Failure: 1})

	v, ok := valueOf(points(t, reader, "ekartoteka.auth.account_status"), attrs{"status": "approved"})
	assert.True(t, ok, "status change by label")
	assert.InDelta(t, float64(1), v, 1e-9, "status change by label")
	assignments := points(t, reader, "ekartoteka.auth.assignment")
	assert.Len(t, assignments, 2, "assignments %v", assignments)
	v, _ = valueOf(assignments, attrs{"result": "success"})
	assert.InDelta(t, float64(2), v, 1e-9, "success %v", v)
	v, _ = valueOf(assignments, attrs{"result": "failure"})
	assert.InDelta(t, float64(1), v, 1e-9, "failure %v", v)
}

func TestEmailMetrics(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewEmailMetrics(provider).RecordEmailSent(context.Background(), "verification", "skipped")

	v, ok := valueOf(points(t, reader, "ekartoteka.email.sent"), attrs{"type": "verification", "result": "skipped"})
	assert.True(t, ok, "email sent")
	assert.InDelta(t, float64(1), v, 1e-9, "email sent")
}

func TestCounterDescriptions(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordLogin(context.Background(), ProviderGoogle, AuthSuccess, "")
	NewEmailMetrics(provider).RecordEmailSent(context.Background(), "other", "success")

	metrics := collect(t, reader)
	got := metrics["ekartoteka.auth.login"].Description
	assert.Equal(t, "Number of login attempts", got, "login description %q", got)
	got = metrics["ekartoteka.email.sent"].Description
	assert.Equal(t, "Number of emails sent", got, "email description %q", got)
}

func TestEmailRecorderAdapter(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	var recorder email.Recorder = NewRecorders(provider, nil).EmailRecorder()
	recorder.RecordSent(email.TypeVoteConfirmation, email.OutcomeFailure)

	v, ok := valueOf(points(t, reader, "ekartoteka.email.sent"), attrs{"type": "vote_confirmation", "result": "failure"})
	assert.True(t, ok, "adapter did not record")
	assert.InDelta(t, float64(1), v, 1e-9, "adapter did not record")
}

// The old recorder added a point without any attribute for an unknown status.
func TestUnknownStatusesAreRecordedAsUnknownAndWarnedOnce(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	logger, buf := bufferLogger()
	recorders := NewRecorders(provider, logger)
	ctx := context.Background()

	recorders.Auth.RecordAccountStatusChange(ctx, "SUSPENDED")
	recorders.Auth.RecordAccountStatusChange(ctx, "SUSPENDED")
	recorders.Voting.RecordStatusChange(ctx, "PAUSED")

	v, ok := valueOf(points(t, reader, "ekartoteka.auth.account_status"), attrs{"status": "unknown"})
	assert.True(t, ok, "account status unknown = %v", v)
	assert.InDelta(t, float64(2), v, 1e-9, "account status unknown = %v", v)
	v, ok = valueOf(points(t, reader, "ekartoteka.voting.status_change"), attrs{"status": "unknown"})
	assert.True(t, ok, "voting status unknown = %v", v)
	assert.InDelta(t, float64(1), v, 1e-9, "voting status unknown = %v", v)
	got := strings.Count(buf.String(), `"msg":"Unknown status recorded as unknown"`)
	assert.Equal(t, 2, got, "warnings %d: %s", got, buf.String())
	assert.Contains(t, buf.String(), `"metric":"ekartoteka.auth.account_status","status":"SUSPENDED"`, "warning fields: %s", buf.String())
}

func TestPasswordResetDescription(t *testing.T) {
	t.Parallel()
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordPasswordReset(context.Background(), AuthSuccess)

	got := collect(t, reader)["ekartoteka.auth.password_reset"].Description
	assert.Equal(t, "Number of password resets completed or failed", got, "description %q", got)
}
