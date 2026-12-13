package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
)

const (
	emailMeterName = "ekartoteka.email"
	attrType       = "type"
)

// EmailMetrics counts send attempts under the ekartoteka.email meter.
type EmailMetrics struct {
	sent metric.Float64Counter
}

// NewEmailMetrics creates the counter on provider (the global one when nil).
func NewEmailMetrics(provider metric.MeterProvider) *EmailMetrics {
	meter := meterOf(provider, emailMeterName)
	return &EmailMetrics{sent: counter(meter, "ekartoteka.email.sent", "Number of emails sent")}
}

// RecordEmailSent counts one attempt. emailType is verification,
// password_reset, account_approved, account_activation, admin_notification,
// vote_confirmation, voting_notification or other; result is success,
// failure or skipped. The email package's Recorder is adapted to it in
// internal/app.
func (m *EmailMetrics) RecordEmailSent(ctx context.Context, emailType, result string) {
	m.sent.Add(ctx, 1, metric.WithAttributes(
		attribute.String(attrType, emailType),
		attribute.String(attrResult, result),
	))
}

// EmailRecorder adapts EmailMetrics to the email package's Recorder, whose
// type and outcome values are the attribute values.
type EmailRecorder struct {
	Metrics *EmailMetrics
}

// RecordSent implements email.Recorder. The interface carries no context.
func (r EmailRecorder) RecordSent(emailType email.Type, result email.Outcome) {
	r.Metrics.RecordEmailSent(context.Background(), string(emailType), string(result))
}
