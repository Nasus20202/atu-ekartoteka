package telemetry

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

const authMeterName = "ekartoteka.auth"

// Attribute keys of the custom metrics.
const (
	attrProvider = "provider"
	attrResult   = "result"
	attrReason   = "reason"
	attrStatus   = "status"
)

// AuthProvider is the `provider` attribute: credentials or google.
type AuthProvider string

// AuthResult is the `result` attribute of logins, registrations, resets and
// verifications.
type AuthResult string

// LoginFailureReason is the `reason` attribute of a failed login.
type LoginFailureReason string

// The providers.
const (
	ProviderCredentials AuthProvider = "credentials"
	ProviderGoogle      AuthProvider = "google"
)

// The results.
const (
	AuthSuccess AuthResult = "success"
	AuthFailure AuthResult = "failure"
)

// The failure reasons of a login. They are metric attribute values, not
// credentials.
const (
	ReasonInvalidCredentials    LoginFailureReason = "invalid_credentials" //nolint:gosec // G101: an attribute value naming the failure, not a credential
	ReasonUserNotFound          LoginFailureReason = "user_not_found"
	ReasonNoPassword            LoginFailureReason = "no_password"
	ReasonInvalidTurnstile      LoginFailureReason = "invalid_turnstile"
	ReasonMissingTurnstile      LoginFailureReason = "missing_turnstile"
	ReasonGoogleEmailUnverified LoginFailureReason = "google_email_unverified"
	ReasonGoogleError           LoginFailureReason = "google_error"
)

// InviteCounts are the accounts of one invitation batch by result.
type InviteCounts struct{ Success, EmailFailed, Skipped, Failure int }

// AssignmentCounts are the apartments of one assignment batch by result.
type AssignmentCounts struct{ Success, Skipped, Failure int }

// accountStatusLabels maps the AccountStatus enum to the `status` attribute.
var accountStatusLabels = map[string]string{
	"PENDING":  "pending",
	"APPROVED": "approved",
	"REJECTED": "rejected",
}

const accountStatusMetric = "ekartoteka.auth.account_status"

// AuthMetrics counts authentication events under the ekartoteka.auth meter.
type AuthMetrics struct {
	login, registration, passwordReset, emailVerification metric.Float64Counter
	invite, accountStatus, assignment                     metric.Float64Counter
	unknown                                               *unknownStatuses
}

// NewAuthMetrics creates the counters on provider, or on the global provider
// when nil (instruments created before Setup start exporting after it). The
// logger warns about an unknown account status (a no-op logger when nil).
func NewAuthMetrics(provider metric.MeterProvider, logger *zap.Logger) *AuthMetrics {
	meter := meterOf(provider, authMeterName)
	return &AuthMetrics{
		unknown:           newUnknownStatuses(logger),
		login:             counter(meter, "ekartoteka.auth.login", "Number of login attempts"),
		registration:      counter(meter, "ekartoteka.auth.registration", "Number of user registrations"),
		passwordReset:     counter(meter, "ekartoteka.auth.password_reset", "Number of password resets completed or failed"),
		emailVerification: counter(meter, "ekartoteka.auth.email_verification", "Number of email verification events"),
		invite:            counter(meter, "ekartoteka.auth.invite", "Number of accounts invited by an admin, by result"),
		accountStatus:     counter(meter, accountStatusMetric, "Number of account status changes made by an admin"),
		assignment:        counter(meter, "ekartoteka.auth.assignment", "Number of apartments assigned to existing accounts, by result"),
	}
}

// RecordLogin counts a login; reason is set only for failures ("" omits it).
func (m *AuthMetrics) RecordLogin(ctx context.Context, provider AuthProvider, result AuthResult, reason LoginFailureReason) {
	attributes := []attribute.KeyValue{
		attribute.String(attrProvider, string(provider)),
		attribute.String(attrResult, string(result)),
	}
	if reason != "" {
		attributes = append(attributes, attribute.String(attrReason, string(reason)))
	}
	m.login.Add(ctx, 1, metric.WithAttributes(attributes...))
}

// RecordRegistration counts a registration.
func (m *AuthMetrics) RecordRegistration(ctx context.Context, provider AuthProvider, result AuthResult) {
	m.registration.Add(ctx, 1, metric.WithAttributes(
		attribute.String(attrProvider, string(provider)),
		attribute.String(attrResult, string(result)),
	))
}

// RecordPasswordReset counts a password reset that was carried out
// (success) or failed while being carried out (failure). A request for a
// reset link, and a link refused as invalid, are not counted.
func (m *AuthMetrics) RecordPasswordReset(ctx context.Context, result AuthResult) {
	m.passwordReset.Add(ctx, 1, metric.WithAttributes(attribute.String(attrResult, string(result))))
}

// RecordEmailVerification counts an email verification.
func (m *AuthMetrics) RecordEmailVerification(ctx context.Context, result AuthResult) {
	m.emailVerification.Add(ctx, 1, metric.WithAttributes(attribute.String(attrResult, string(result))))
}

// RecordInvites adds each result above zero once for the batch.
func (m *AuthMetrics) RecordInvites(ctx context.Context, counts InviteCounts) {
	addPositive(ctx, m.invite, []resultCount{
		{"success", counts.Success},
		{"email_failed", counts.EmailFailed},
		{"skipped", counts.Skipped},
		{"failure", counts.Failure},
	})
}

// RecordAccountStatusChange counts a saved status change; status is the
// AccountStatus enum value (PENDING, APPROVED, REJECTED). Any other value is
// counted as `unknown` and warned about once.
func (m *AuthMetrics) RecordAccountStatusChange(ctx context.Context, status string) {
	label := m.unknown.label(ctx, accountStatusMetric, accountStatusLabels, status)
	m.accountStatus.Add(ctx, 1, metric.WithAttributes(attribute.String(attrStatus, label)))
}

// RecordAssignments adds each result above zero once for the batch.
func (m *AuthMetrics) RecordAssignments(ctx context.Context, counts AssignmentCounts) {
	addPositive(ctx, m.assignment, []resultCount{
		{"success", counts.Success},
		{"skipped", counts.Skipped},
		{"failure", counts.Failure},
	})
}

type resultCount struct {
	result string
	count  int
}

func addPositive(ctx context.Context, instrument metric.Float64Counter, counts []resultCount) {
	for _, entry := range counts {
		if entry.count > 0 {
			instrument.Add(ctx, float64(entry.count), metric.WithAttributes(attribute.String(attrResult, entry.result)))
		}
	}
}

func meterOf(provider metric.MeterProvider, name string) metric.Meter {
	if provider == nil {
		provider = otel.GetMeterProvider()
	}
	return provider.Meter(name)
}

// counter creates a counter; the API returns a working no-op instrument with
// the error, which only reports an invalid name, so the error is dropped.
func counter(meter metric.Meter, name, description string) metric.Float64Counter {
	instrument, _ := meter.Float64Counter(name, metric.WithDescription(description))
	return instrument
}
