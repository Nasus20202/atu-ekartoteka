package email

import (
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type sentRecord struct {
	Type   Type
	Result Outcome
}

type fakeRecorder struct{ calls []sentRecord }

func (f *fakeRecorder) RecordSent(t Type, r Outcome) { f.calls = append(f.calls, sentRecord{t, r}) }

func testLogger() (*zap.Logger, *bytes.Buffer) {
	var buf bytes.Buffer
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	core := zapcore.NewCore(zapcore.NewJSONEncoder(encCfg), zapcore.AddSync(&buf), zapcore.DebugLevel)
	return zap.New(core), &buf
}

func testService(cfg Config, opts ...Option) (*Service, *fakeRecorder, *bytes.Buffer) {
	logger, buf := testLogger()
	rec := &fakeRecorder{}
	fixed := func() time.Time { return time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC) }
	return NewService(cfg, logger, append([]Option{WithRecorder(rec), WithClock(fixed)}, opts...)...), rec, buf
}

func localConfig(port int) Config {
	return Config{
		From: "noreply@ekartoteka.test", Host: "127.0.0.1", Port: port,
		User: "user", Pass: "pass",
	}
}

func parseCaptured(t *testing.T, data string) (header mail.Header, text, html string) {
	t.Helper()
	msg, err := mail.ReadMessage(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil || mediaType != "multipart/alternative" {
		t.Fatalf("content type = %q, %v", mediaType, err)
	}
	reader := multipart.NewReader(msg.Body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		// The transfer encoding is the sender library's choice; decode by
		// header, as a mail reader does.
		var decoded io.Reader = part
		if strings.EqualFold(part.Header.Get("Content-Transfer-Encoding"), "quoted-printable") {
			decoded = quotedprintable.NewReader(part)
		} else if strings.EqualFold(part.Header.Get("Content-Transfer-Encoding"), "base64") {
			decoded = base64.NewDecoder(base64.StdEncoding, part)
		}
		body, _ := io.ReadAll(decoded)
		partType, _, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		switch partType {
		case "text/plain":
			text = string(body)
		case "text/html":
			html = string(body)
		}
	}
	return msg.Header, text, html
}

func TestSendDeliversMultipartMessage(t *testing.T) {
	srv := startFakeServer(t, func(*fakeServer) {})
	cfg := localConfig(srv.port())
	cfg.FromName = "ATU Ekartoteka"
	svc, rec, logs := testService(cfg)
	content := Content{Subject: "Potwierdź swój adres – zażółć", HTML: "<p>Zażółć gęślą</p>", Text: "Zażółć gęślą"}

	got := svc.Send(context.Background(), Message{Type: TypeVerification, To: "Anna@Example.com", Content: content})

	if got != (Result{OK: true, Delivery: DeliverySent}) {
		t.Fatalf("result = %+v", got)
	}
	mails := srv.received()
	if len(mails) != 1 {
		t.Fatalf("got %d mails", len(mails))
	}
	header, text, html := parseCaptured(t, mails[0].Data)
	decoded, _ := new(mime.WordDecoder).DecodeHeader(header.Get("Subject"))
	if decoded != content.Subject || header.Get("From") != `"ATU Ekartoteka" <noreply@ekartoteka.test>` || header.Get("To") != "<Anna@Example.com>" {
		t.Errorf("headers: subject=%q from=%q to=%q", decoded, header.Get("From"), header.Get("To"))
	}
	if text != content.Text || html != content.HTML {
		t.Errorf("parts: text=%q html=%q", text, html)
	}
	if mails[0].AuthLine != "AUTH PLAIN "+plainCredentials("user", "pass") {
		t.Errorf("auth = %q", mails[0].AuthLine)
	}
	if want := []sentRecord{{TypeVerification, OutcomeSuccess}}; len(rec.calls) != 1 || rec.calls[0] != want[0] {
		t.Errorf("metrics = %+v", rec.calls)
	}
	if out := logs.String(); !strings.Contains(out, `"msg":"Email sent"`) || !strings.Contains(out, `"messageId":"<`) ||
		strings.Contains(out, "example.com") || strings.Contains(out, "Zażółć") {
		t.Errorf("log = %s", out)
	}
}

func TestSendSkippedWithoutHost(t *testing.T) {
	for _, development := range []bool{false, true} {
		svc, rec, logs := testService(Config{Development: development})
		got := svc.Send(context.Background(), Message{Type: TypePasswordReset, To: "a@b.c", Content: Content{Text: "secret body"}})
		if got != (Result{OK: true, Delivery: DeliverySkipped}) {
			t.Fatalf("result = %+v", got)
		}
		if len(rec.calls) != 1 || rec.calls[0] != (sentRecord{TypePasswordReset, OutcomeSkipped}) {
			t.Errorf("metrics = %+v", rec.calls)
		}
		out := logs.String()
		if !strings.Contains(out, "SMTP_HOST not configured - emails will be skipped") || !strings.Contains(out, "Email skipped (SMTP not configured)") {
			t.Errorf("log = %s", out)
		}
		if strings.Contains(out, "secret body") != development {
			t.Errorf("development=%v logs text: %s", development, out)
		}
	}
}

func TestSendFailureIsAValue(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.rejectRcp = true })
	svc, rec, logs := testService(localConfig(srv.port()))

	got := svc.Send(context.Background(), Message{Type: TypeOther, To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	if got != (Result{Reason: ReasonSendFailed}) {
		t.Fatalf("result = %+v", got)
	}
	if len(rec.calls) != 1 || rec.calls[0] != (sentRecord{TypeOther, OutcomeFailure}) {
		t.Errorf("metrics = %+v", rec.calls)
	}
	out := logs.String()
	if !strings.Contains(out, `"msg":"Email failed"`) || !strings.Contains(out, `"level":"ERROR"`) || strings.Contains(out, "a@example.com") && !strings.Contains(out, "550") {
		t.Errorf("log = %s", out)
	}
}

func TestSendFailsWhenServerUnreachable(t *testing.T) {
	svc, rec, _ := testService(localConfig(1))
	got := svc.Send(context.Background(), Message{Type: TypeVerification, To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	if got.OK || got.Reason != ReasonSendFailed || rec.calls[0].Result != OutcomeFailure {
		t.Errorf("result = %+v metrics = %+v", got, rec.calls)
	}
}

func TestSendRejectsInvalidRecipient(t *testing.T) {
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, _ := testService(localConfig(srv.port()))
	got := svc.Send(context.Background(), Message{To: "not an address", Content: Content{Subject: "s", HTML: "h"}})
	if got.OK || len(srv.received()) != 0 {
		t.Errorf("result = %+v, mails = %d", got, len(srv.received()))
	}
}

func TestSecureUsesImplicitTLS(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.implicit = true })
	cfg := localConfig(srv.port())
	cfg.Secure = true
	svc, _, _ := testService(cfg)

	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	if !got.OK || len(srv.received()) != 1 {
		t.Fatalf("result = %+v mails = %d", got, len(srv.received()))
	}
}

func TestSecureFalseUsesSTARTTLSWhenOffered(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.starttls = true })
	svc, _, _ := testService(localConfig(srv.port()))

	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	if !got.OK || !srv.seen("STARTTLS") {
		t.Fatalf("result = %+v, starttls seen = %v", got, srv.seen("STARTTLS"))
	}
}

func TestSecureFalseSendsPlainWhenNotOffered(t *testing.T) {
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, _ := testService(localConfig(srv.port()))
	if got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}}); !got.OK || srv.seen("STARTTLS") {
		t.Fatalf("result = %+v", got)
	}
}

func TestCertificatesVerifiedInProduction(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.implicit = true })
	cfg := localConfig(srv.port())
	cfg.Secure = true
	cfg.VerifyCertificates = true
	svc, _, _ := testService(cfg)
	if got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}}); got.OK {
		t.Fatal("self-signed certificate was accepted")
	}
}

func TestAuthLoginWhenPlainNotOffered(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.advertise = "AUTH LOGIN" })
	svc, _, _ := testService(localConfig(srv.port()))
	if got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}}); !got.OK {
		t.Fatalf("result = %+v", got)
	}
	if !srv.seen("AUTH LOGIN") {
		t.Error("AUTH LOGIN not used")
	}
}

// Credentials are configured but the server offers no AUTH: go-mail fails
// the delivery instead of silently sending unauthenticated mail (the old
// stack sent it plain). Without credentials the send stays unauthenticated.
func TestFailsWhenServerDoesNotAdvertiseConfiguredAuth(t *testing.T) {
	srv := startFakeServer(t, func(s *fakeServer) { s.advertise = "" })
	svc, _, _ := testService(localConfig(srv.port()))
	if got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}}); got.OK || srv.seen("AUTH") {
		t.Fatalf("result = %+v", got)
	}
	cfg := localConfig(srv.port())
	cfg.User, cfg.Pass = "", ""
	svc, _, _ = testService(cfg)
	if got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}}); !got.OK || srv.seen("AUTH") {
		t.Fatalf("unauthenticated result = %+v", got)
	}
}

func TestVerifyConnection(t *testing.T) {
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, logs := testService(localConfig(srv.port()))
	if !svc.Verify(context.Background()) || !strings.Contains(logs.String(), "SMTP connection verified successfully") {
		t.Errorf("verify failed: %s", logs.String())
	}
	down, _, logs := testService(localConfig(1))
	if down.Verify(context.Background()) || !strings.Contains(logs.String(), "SMTP connection verification failed") {
		t.Errorf("verify on a closed port: %s", logs.String())
	}
	off, _, logs := testService(Config{})
	if !off.Verify(context.Background()) || !strings.Contains(logs.String(), "SMTP connection verification skipped (SMTP not configured)") {
		t.Errorf("verify unconfigured: %s", logs.String())
	}
}
