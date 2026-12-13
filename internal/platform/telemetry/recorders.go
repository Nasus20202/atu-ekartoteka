package telemetry

import (
	"go.opentelemetry.io/otel/metric"

	"go.uber.org/zap"
)

// Recorders are the custom metric recorders the domains take as
// dependencies. They use the global meter provider, so they can be created
// before Setup and record nothing while telemetry is disabled.
type Recorders struct {
	Auth   *AuthMetrics
	Email  *EmailMetrics
	Import *ImportMetrics
	Voting *VotingMetrics
}

// NewRecorders creates every recorder on provider, or on the global one when
// nil. The logger receives the warnings about unknown statuses.
func NewRecorders(provider metric.MeterProvider, logger *zap.Logger) Recorders {
	return Recorders{
		Auth:   NewAuthMetrics(provider, logger),
		Email:  NewEmailMetrics(provider),
		Import: NewImportMetrics(provider),
		Voting: NewVotingMetrics(provider, logger),
	}
}

// EmailRecorder returns the adapter to pass to email.WithRecorder.
func (r Recorders) EmailRecorder() EmailRecorder {
	return EmailRecorder{Metrics: r.Email}
}
