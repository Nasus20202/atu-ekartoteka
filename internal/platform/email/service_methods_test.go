package email

import (
	"context"
	"errors"
	"mime"

	"strings"
	"testing"
	"time"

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
			if got := c.send(svc); got != (Result{OK: true, Delivery: DeliverySent}) {
				t.Fatalf("result = %+v", got)
			}
			if len(rec.calls) != 1 || rec.calls[0] != (sentRecord{c.want, OutcomeSuccess}) {
				t.Errorf("metrics = %+v", rec.calls)
			}
			header, _, html := parseCaptured(t, srv.received()[0].Data)
			subject, _ := new(mime.WordDecoder).DecodeHeader(header.Get("Subject"))
			if !strings.Contains(html, "ATU Ekartoteka") || subject != c.subject {
				t.Errorf("subject header = %q (decoded %q)", header.Get("Subject"), subject)
			}
		})
	}
}

func TestVerificationLogsFingerprintNotToken(t *testing.T) {
	svc, _, logs := testService(Config{})
	svc.SendVerification(context.Background(), "u@example.com", "secret-token", "Jan")
	out := logs.String()
	if !strings.Contains(out, `"tokenLength":12`) || !strings.Contains(out, `"hasName":true`) || !strings.Contains(out, `"tokenFingerprint":"`+tokenFingerprint("secret-token")+`"`) {
		t.Errorf("log = %s", out)
	}
	if strings.Contains(out, "secret-token") || strings.Contains(out, "u@example.com") || len(tokenFingerprint("x")) != 12 {
		t.Errorf("leaked: %s", out)
	}
}

func TestSendFailureForwardsToTheCaller(t *testing.T) {
	svc, rec, _ := testService(localConfig(1))
	if got := svc.SendAccountApproved(context.Background(), "u@example.com", ""); got.OK || got.Reason != ReasonSendFailed || rec.calls[0].Result != OutcomeFailure {
		t.Errorf("result = %+v", got)
	}
}

func TestDeliverContentBuildFailure(t *testing.T) {
	service := NewService(Config{}, zap.NewNop())
	result := service.deliverContent(context.Background(), TypeVerification, "a@example.com", func() (Content, error) {
		return Content{}, errors.New("template broke")
	})
	if result != resultFailed {
		t.Errorf("result = %+v, want failure", result)
	}
}

func TestComposeUnknownTemplateFails(t *testing.T) {
	if _, err := compose("Subject", "pre", "Title", "no-such-body", nil); err == nil {
		t.Error("unknown body template must fail")
	}
	if _, err := renderHTML("", "Title", "no-such-body", nil); err == nil {
		t.Error("renderHTML with unknown template must fail")
	}
	if _, err := renderText("Title", "no-such-body", nil); err == nil {
		t.Error("renderText with unknown template must fail")
	}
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
	if _, err := badFrom.deliver(ctx, msg, "env@example.com", now); err == nil {
		t.Error("bad From with a name must fail")
	}
	badFrom.FromName = ""
	if _, err := badFrom.deliver(ctx, msg, "env@example.com", now); err == nil {
		t.Error("bad From without a name must fail")
	}
	good := Config{Host: "127.0.0.1", From: "sender@example.com"}
	if _, err := good.deliver(ctx, msg, "not an envelope", now); err == nil {
		t.Error("bad envelope sender must fail")
	}
	badTo := msg
	badTo.To = "not an address"
	if _, err := good.deliver(ctx, badTo, "env@example.com", now); err == nil {
		t.Error("bad recipient must fail")
	}
	if err := (Config{}).verify(ctx); err == nil {
		t.Error("verify without a host must fail at client construction")
	}
}
