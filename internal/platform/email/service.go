package email

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

const tokenFingerprintLength = 12

// Clock returns the current time for the Date header.
type Clock func() time.Time

// Service sends e-mails over SMTP. Every method returns a Result and never fails loudly.
type Service struct {
	cfg      Config
	logger   *zap.Logger
	recorder Recorder
	now      Clock
}

// Option customises a Service.
type Option func(*Service)

// WithRecorder sets the metric recorder.
func WithRecorder(r Recorder) Option { return func(s *Service) { s.recorder = r } }

// WithClock sets the time source of the Date header.
func WithClock(c Clock) Option { return func(s *Service) { s.now = c } }

type noopRecorder struct{}

func (noopRecorder) RecordSent(Type, Outcome) {}

// NewService creates a service; with an unconfigured SMTP host it only logs a warning.
func NewService(cfg Config, logger *zap.Logger, opts ...Option) *Service {
	s := &Service{cfg: cfg, logger: logger, recorder: noopRecorder{}, now: time.Now}
	for _, opt := range opts {
		opt(s)
	}
	if !cfg.Enabled() {
		logger.Warn("SMTP_HOST not configured - emails will be skipped")
	}
	return s
}

// Send delivers one message.
func (s *Service) Send(ctx context.Context, msg Message) Result {
	emailType := msg.Type
	if emailType == "" {
		emailType = TypeOther
	}
	if !s.cfg.Enabled() {
		fields := []zap.Field{zap.String("type", string(emailType))}
		if s.cfg.Development {
			fields = append(fields, zap.String("text", msg.Text))
		}
		logging.FromContext(ctx, s.logger).Info("Email skipped (SMTP not configured)", fields...)
		s.recorder.RecordSent(emailType, OutcomeSkipped)
		return resultSkipped
	}
	from, _, err := s.addresses(msg.To)
	if err == nil {
		var id string
		id, err = s.cfg.deliver(ctx, msg, from, s.now())
		if err == nil {
			logging.FromContext(ctx, s.logger).Info("Email sent", zap.String("type", string(emailType)), zap.String("result", "success"), zap.Any("messageId", id))
			s.recorder.RecordSent(emailType, OutcomeSuccess)
			return resultSent
		}
	}
	logging.FromContext(ctx, s.logger).Error("Email failed", zap.Error(err), zap.String("type", string(emailType)), zap.String("result", "failure"))
	s.recorder.RecordSent(emailType, OutcomeFailure)
	return resultFailed
}

func (s *Service) addresses(recipient string) (from, to string, err error) {
	if from, err = address(s.cfg.From); err != nil {
		return "", "", err
	}
	to, err = address(recipient)
	return from, to, err
}

// Verify checks the SMTP connection; it is true when SMTP is not configured.
func (s *Service) Verify(ctx context.Context) bool {
	if !s.cfg.Enabled() {
		logging.FromContext(ctx, s.logger).Info("SMTP connection verification skipped (SMTP not configured)")
		return true
	}
	if err := s.cfg.verify(ctx); err != nil {
		logging.FromContext(ctx, s.logger).Error("SMTP connection verification failed", zap.Error(err))
		return false
	}
	logging.FromContext(ctx, s.logger).Info("SMTP connection verified successfully")
	return true
}

func (s *Service) deliverContent(ctx context.Context, emailType Type, to string, build func() (Content, error)) Result {
	content, err := build()
	if err != nil {
		logging.FromContext(ctx, s.logger).Error("Email message could not be built", zap.Error(err), zap.String("type", string(emailType)), zap.String("result", "failure"))
		s.recorder.RecordSent(emailType, OutcomeFailure)
		return resultFailed
	}
	return s.Send(ctx, Message{Type: emailType, To: to, Content: content})
}

func tokenFingerprint(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])[:tokenFingerprintLength]
}
