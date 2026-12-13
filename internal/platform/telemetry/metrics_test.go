package telemetry

import (
	"context"
	"strings"
	"testing"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

type attrs = map[string]string

func TestAuthMetricsLogin(t *testing.T) {
	reader, provider := newReader()
	m := NewAuthMetrics(provider, nil)
	ctx := context.Background()

	m.RecordLogin(ctx, ProviderCredentials, AuthFailure, ReasonUserNotFound)
	m.RecordLogin(ctx, ProviderGoogle, AuthSuccess, "")

	got := points(t, reader, "ekartoteka.auth.login")
	if v, ok := valueOf(got, attrs{"provider": "credentials", "result": "failure", "reason": "user_not_found"}); !ok || v != 1 {
		t.Errorf("failure with reason: %v", got)
	}
	if v, ok := valueOf(got, attrs{"provider": "google", "result": "success"}); !ok || v != 1 {
		t.Errorf("success without reason: %v", got)
	}
}

func TestAuthMetricsRegistrationResetVerification(t *testing.T) {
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
		if v, ok := valueOf(points(t, reader, check.name), check.attrs); !ok || v != 1 {
			t.Errorf("%s %v missing", check.name, check.attrs)
		}
	}
}

func TestAuthMetricsInvitesCountEachResultAboveZero(t *testing.T) {
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordInvites(context.Background(), InviteCounts{Success: 3, EmailFailed: 1, Skipped: 0, Failure: 2})

	got := points(t, reader, "ekartoteka.auth.invite")
	want := []point{
		{attrs{"result": "email_failed"}, 1},
		{attrs{"result": "failure"}, 2},
		{attrs{"result": "success"}, 3},
	}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if key(got[i].attributes) != key(want[i].attributes) || got[i].value != want[i].value {
			t.Errorf("point %d: %v, want %v", i, got[i], want[i])
		}
	}
}

func TestAuthMetricsAccountChanges(t *testing.T) {
	reader, provider := newReader()
	m := NewAuthMetrics(provider, nil)
	m.RecordAccountStatusChange(context.Background(), "APPROVED")
	m.RecordAssignments(context.Background(), AssignmentCounts{Success: 2, Skipped: 0, Failure: 1})

	if v, ok := valueOf(points(t, reader, "ekartoteka.auth.account_status"), attrs{"status": "approved"}); !ok || v != 1 {
		t.Error("status change by label")
	}
	assignments := points(t, reader, "ekartoteka.auth.assignment")
	if len(assignments) != 2 {
		t.Errorf("assignments %v", assignments)
	}
	if v, _ := valueOf(assignments, attrs{"result": "success"}); v != 2 {
		t.Errorf("success %v", v)
	}
	if v, _ := valueOf(assignments, attrs{"result": "failure"}); v != 1 {
		t.Errorf("failure %v", v)
	}
}

func TestEmailMetrics(t *testing.T) {
	reader, provider := newReader()
	NewEmailMetrics(provider).RecordEmailSent(context.Background(), "verification", "skipped")

	if v, ok := valueOf(points(t, reader, "ekartoteka.email.sent"), attrs{"type": "verification", "result": "skipped"}); !ok || v != 1 {
		t.Error("email sent")
	}
}

func TestCounterDescriptions(t *testing.T) {
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordLogin(context.Background(), ProviderGoogle, AuthSuccess, "")
	NewEmailMetrics(provider).RecordEmailSent(context.Background(), "other", "success")

	metrics := collect(t, reader)
	if got := metrics["ekartoteka.auth.login"].Description; got != "Number of login attempts" {
		t.Errorf("login description %q", got)
	}
	if got := metrics["ekartoteka.email.sent"].Description; got != "Number of emails sent" {
		t.Errorf("email description %q", got)
	}
}

func TestEmailRecorderAdapter(t *testing.T) {
	reader, provider := newReader()
	var recorder email.Recorder = NewRecorders(provider, nil).EmailRecorder()
	recorder.RecordSent(email.TypeVoteConfirmation, email.OutcomeFailure)

	if v, ok := valueOf(points(t, reader, "ekartoteka.email.sent"), attrs{"type": "vote_confirmation", "result": "failure"}); !ok || v != 1 {
		t.Error("adapter did not record")
	}
}

// The old recorder added a point without any attribute for an unknown status.
func TestUnknownStatusesAreRecordedAsUnknownAndWarnedOnce(t *testing.T) {
	reader, provider := newReader()
	logger, buf := bufferLogger()
	recorders := NewRecorders(provider, logger)
	ctx := context.Background()

	recorders.Auth.RecordAccountStatusChange(ctx, "SUSPENDED")
	recorders.Auth.RecordAccountStatusChange(ctx, "SUSPENDED")
	recorders.Voting.RecordStatusChange(ctx, "PAUSED")

	if v, ok := valueOf(points(t, reader, "ekartoteka.auth.account_status"), attrs{"status": "unknown"}); !ok || v != 2 {
		t.Errorf("account status unknown = %v", v)
	}
	if v, ok := valueOf(points(t, reader, "ekartoteka.voting.status_change"), attrs{"status": "unknown"}); !ok || v != 1 {
		t.Errorf("voting status unknown = %v", v)
	}
	if got := strings.Count(buf.String(), `"msg":"Unknown status recorded as unknown"`); got != 2 {
		t.Errorf("warnings %d: %s", got, buf.String())
	}
	if !strings.Contains(buf.String(), `"metric":"ekartoteka.auth.account_status","status":"SUSPENDED"`) {
		t.Errorf("warning fields: %s", buf.String())
	}
}

func TestPasswordResetDescription(t *testing.T) {
	reader, provider := newReader()
	NewAuthMetrics(provider, nil).RecordPasswordReset(context.Background(), AuthSuccess)

	if got := collect(t, reader)["ekartoteka.auth.password_reset"].Description; got != "Number of password resets completed or failed" {
		t.Errorf("description %q", got)
	}
}
