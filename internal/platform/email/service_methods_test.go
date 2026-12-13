package email

import (
	"context"
	"errors"
	"mime"

	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestSendMethodsUseTheirTypeAndSubject(t *testing.T) {
	t.Setenv("APP_URL", testAppURL)
	ctx := context.Background()
	ballots := []BallotSummary{{Apartment: "1", Answers: []Answer{{Question: "Q", Answer: "A"}}}}
	cases := []struct {
		name    string
		send    func(*Service) Result
		want    Type
		subject string
	}{
		{"verification", func(s *Service) Result { return s.SendVerification(ctx, "u@example.com", "tok", "Jan") }, TypeVerification, subjectVerification},
		{"reset", func(s *Service) Result { return s.SendPasswordReset(ctx, "u@example.com", "tok", "") }, TypePasswordReset, subjectReset},
		{"approved", func(s *Service) Result { return s.SendAccountApproved(ctx, "u@example.com", "Jan") }, TypeAccountApproved, subjectAccountApproved},
		{"activation", func(s *Service) Result { return s.SendAccountActivation(ctx, "u@example.com", "pw", "") }, TypeAccountActivation, subjectAccountActivation},
		{"admin", func(s *Service) Result {
			return s.SendNewUserNotificationToAdmin(ctx, "admin@example.com", "u@example.com", "Jan", "2026-01-02")
		}, TypeAdminNotification, subjectNewUserAdmin},
		{"voteConfirmation", func(s *Service) Result {
			return s.SendVoteConfirmation(ctx, "u@example.com", "tok", "T", ballots, 15, "Jan")
		}, TypeVoteConfirmation, subjectVoteConfirmation},
		{"votingNotification", func(s *Service) Result {
			return s.SendVotingNotification(ctx, "u@example.com", "v1", "T", "H", "", "")
		}, TypeVotingNotification, subjectVotingNotification},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			srv := startFakeServer(t, func(*fakeServer) {})
			svc, rec, _ := testService(localConfig(srv.port()))
			got := c.send(svc)
			require.Equal(t, (Result{OK: true, Delivery: DeliverySent}), got, "result = %+v", got)
			assert.Equal(t, 1, len(rec.calls), "metrics = %+v", rec.calls)
			assert.Equal(t, (sentRecord{c.want, OutcomeSuccess}), rec.calls[0], "metrics = %+v", rec.calls)
			header, _, html := parseCaptured(t, srv.received()[0].Data)
			subject, _ := new(mime.WordDecoder).DecodeHeader(header.Get("Subject"))
			assert.True(t, strings.Contains(html, "ATU Ekartoteka"), "subject header = %q (decoded %q)", header.Get("Subject"), subject)
			assert.Equal(t, c.subject, subject, "subject header = %q (decoded %q)", header.Get("Subject"), subject)
		})
	}
}

func TestVerificationLogsFingerprintNotToken(t *testing.T) {
	svc, _, logs := testService(Config{})
	svc.SendVerification(context.Background(), "u@example.com", "secret-token", "Jan")
	out := logs.String()
	assert.True(t, strings.Contains(out, `"tokenLength":12`), "log = %s", out)
	assert.True(t, strings.Contains(out, `"hasName":true`), "log = %s", out)
	assert.True(t, strings.Contains(out, `"tokenFingerprint":"`+tokenFingerprint("secret-token")+`"`), "log = %s", out)
	assert.False(t, strings.Contains(out, "secret-token"), "leaked: %s", out)
	assert.False(t, strings.Contains(out, "u@example.com"), "leaked: %s", out)
	assert.Equal(t, 12, len(tokenFingerprint("x")), "leaked: %s", out)
}

func TestSendFailureForwardsToTheCaller(t *testing.T) {
	svc, rec, _ := testService(localConfig(1))
	got := svc.SendAccountApproved(context.Background(), "u@example.com", "")
	assert.False(t, got.OK, "result = %+v", got)
	assert.Equal(t, ReasonSendFailed, got.Reason, "result = %+v", got)
	assert.Equal(t, OutcomeFailure, rec.calls[0].Result, "result = %+v", got)
}

func TestDeliverContentBuildFailure(t *testing.T) {
	service := NewService(Config{}, zap.NewNop())
	result := service.deliverContent(context.Background(), TypeVerification, "a@example.com", func() (Content, error) {
		return Content{}, errors.New("template broke")
	})
	assert.Equal(t, resultFailed, result, "result = %+v, want failure", result)
}

func TestComposeUnknownTemplateFails(t *testing.T) {
	_, err := compose("Subject", "pre", "Title", "no-such-body", nil)
	assert.NotNil(t, err, "unknown body template must fail")
	_, err = renderHTML("", "Title", "no-such-body", nil)
	assert.NotNil(t, err, "renderHTML with unknown template must fail")
	_, err = renderText("Title", "no-such-body", nil)
	assert.NotNil(t, err, "renderText with unknown template must fail")
}

func TestNoopRecorderAcceptsEverything(_ *testing.T) {
	recorder := noopRecorder{}
	recorder.RecordSent(TypeVerification, OutcomeSuccess)
	recorder.RecordSent(TypePasswordReset, OutcomeFailure)
	recorder.RecordSent(TypeOther, OutcomeSkipped)
}

func TestDeliverRejectsBadAddresses(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	msg := Message{To: "user@example.com", Subject: "x", HTML: "<p>x</p>"}

	badFrom := Config{Host: "127.0.0.1", From: "not an address", FromName: "Sender"}
	_, err := badFrom.deliver(ctx, msg, "env@example.com", now)
	assert.NotNil(t, err, "bad From with a name must fail")
	badFrom.FromName = ""
	_, err = badFrom.deliver(ctx, msg, "env@example.com", now)
	assert.NotNil(t, err, "bad From without a name must fail")
	good := Config{Host: "127.0.0.1", From: "sender@example.com"}
	_, err = good.deliver(ctx, msg, "not an envelope", now)
	assert.NotNil(t, err, "bad envelope sender must fail")
	badTo := msg
	badTo.To = "not an address"
	_, err = good.deliver(ctx, badTo, "env@example.com", now)
	assert.NotNil(t, err, "bad recipient must fail")
	err = (Config{}).verify(ctx)
	assert.NotNil(t, err, "verify without a host must fail at client construction")
}
