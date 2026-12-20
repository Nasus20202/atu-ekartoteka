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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	require.NoError(t, err)
	mediaType, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	require.NoError(t, err, "content type = %q, %v", mediaType, err)
	require.Equal(t, "multipart/alternative", mediaType, "content type = %q, %v", mediaType, err)
	reader := multipart.NewReader(msg.Body, params["boundary"])
	for {
		part, err := reader.NextPart()
		if err == io.EOF {
			break
		}
		require.NoError(t, err)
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
	t.Parallel()
	srv := startFakeServer(t, func(*fakeServer) {})
	cfg := localConfig(srv.port())
	cfg.FromName = "ATU Ekartoteka"
	svc, rec, logs := testService(cfg)
	content := Content{Subject: "Potwierdź swój adres – zażółć", HTML: "<p>Zażółć gęślą</p>", Text: "Zażółć gęślą"}

	got := svc.Send(context.Background(), Message{Type: TypeVerification, To: "Anna@Example.com", Content: content})

	require.Equal(t, (Result{OK: true, Delivery: DeliverySent}), got, "result = %+v", got)
	mails := srv.received()
	require.Len(t, mails, 1, "got %d mails", len(mails))
	header, text, html := parseCaptured(t, mails[0].Data)
	decoded, _ := new(mime.WordDecoder).DecodeHeader(header.Get("Subject"))
	assert.Equal(t, content.Subject, decoded, "headers: subject=%q from=%q to=%q", decoded, header.Get("From"), header.Get("To"))
	assert.Equal(t, `"ATU Ekartoteka" <noreply@ekartoteka.test>`, header.Get("From"), "headers: subject=%q from=%q to=%q", decoded, header.Get("From"), header.Get("To"))
	assert.Equal(t, "<Anna@Example.com>", header.Get("To"), "headers: subject=%q from=%q to=%q", decoded, header.Get("From"), header.Get("To"))
	assert.Equal(t, content.Text, text, "parts: text=%q html=%q", text, html)
	assert.Equal(t, content.HTML, html, "parts: text=%q html=%q", text, html)
	assert.Equal(t, "AUTH PLAIN "+plainCredentials("user", "pass"), mails[0].AuthLine, "auth = %q", mails[0].AuthLine)
	want := []sentRecord{{TypeVerification, OutcomeSuccess}}
	assert.Len(t, rec.calls, 1, "metrics = %+v", rec.calls)
	assert.Equal(t, want[0], rec.calls[0], "metrics = %+v", rec.calls)
	out := logs.String()
	assert.Contains(t, out, `"msg":"Email sent"`, "log = %s", out)
	assert.Contains(t, out, `"messageId":"<`, "log = %s", out)
	assert.NotContains(t, out, "example.com", "log = %s", out)
	assert.NotContains(t, out, "Zażółć", "log = %s", out)
}

func TestMessageIDHasOnePairOfBrackets(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(*fakeServer) {})
	id, err := localConfig(srv.port()).deliver(context.Background(),
		Message{To: "owner@example.com", Subject: "Subject", Text: "text", HTML: "<p>html</p>"},
		"noreply@ekartoteka.test", time.Now())
	require.NoError(t, err)
	assert.Regexp(t, `^<[0-9a-f-]+@ekartoteka\.test>$`, id)

	mails := srv.received()
	require.Len(t, mails, 1)
	header, _, _ := parseCaptured(t, mails[0].Data)
	assert.Equal(t, id, header.Get("Message-ID"))
}

func TestSendSkippedWithoutHost(t *testing.T) {
	t.Parallel()
	for _, development := range []bool{false, true} {
		svc, rec, logs := testService(Config{Development: development})
		got := svc.Send(context.Background(), Message{Type: TypePasswordReset, To: "a@b.c", Content: Content{Text: "secret body"}})
		require.Equal(t, (Result{OK: true, Delivery: DeliverySkipped}), got, "result = %+v", got)
		assert.Len(t, rec.calls, 1, "metrics = %+v", rec.calls)
		assert.Equal(t, (sentRecord{TypePasswordReset, OutcomeSkipped}), rec.calls[0], "metrics = %+v", rec.calls)
		out := logs.String()
		assert.Contains(t, out, "SMTP_HOST not configured - emails will be skipped", "log = %s", out)
		assert.Contains(t, out, "Email skipped (SMTP not configured)", "log = %s", out)
		assert.Equal(t, development, strings.Contains(out, "secret body"), "development=%v logs text: %s", development, out)
	}
}

func TestSendFailureIsAValue(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.rejectRcp = true })
	svc, rec, logs := testService(localConfig(srv.port()))

	got := svc.Send(context.Background(), Message{Type: TypeOther, To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	require.Equal(t, (Result{Reason: ReasonSendFailed}), got, "result = %+v", got)
	assert.Len(t, rec.calls, 1, "metrics = %+v", rec.calls)
	assert.Equal(t, (sentRecord{TypeOther, OutcomeFailure}), rec.calls[0], "metrics = %+v", rec.calls)
	out := logs.String()
	assert.Contains(t, out, `"msg":"Email failed"`, "log = %s", out)
	assert.Contains(t, out, `"level":"ERROR"`, "log = %s", out)
	assert.False(t, strings.Contains(out, "a@example.com") && !strings.Contains(out, "550"), "log = %s", out)
}

func TestSendFailsWhenServerUnreachable(t *testing.T) {
	t.Parallel()
	svc, rec, _ := testService(localConfig(1))
	got := svc.Send(context.Background(), Message{Type: TypeVerification, To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	assert.False(t, got.OK, "result = %+v metrics = %+v", got, rec.calls)
	assert.Equal(t, ReasonSendFailed, got.Reason, "result = %+v metrics = %+v", got, rec.calls)
	assert.Equal(t, OutcomeFailure, rec.calls[0].Result, "result = %+v metrics = %+v", got, rec.calls)
}

func TestSendRejectsInvalidRecipient(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, _ := testService(localConfig(srv.port()))
	got := svc.Send(context.Background(), Message{To: "not an address", Content: Content{Subject: "s", HTML: "h"}})
	assert.False(t, got.OK, "result = %+v, mails = %d", got, len(srv.received()))
	assert.Empty(t, srv.received(), "result = %+v, mails = %d", got, len(srv.received()))
}

func TestSecureUsesImplicitTLS(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.implicit = true })
	cfg := localConfig(srv.port())
	cfg.Secure = true
	svc, _, _ := testService(cfg)

	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	require.True(t, got.OK, "result = %+v mails = %d", got, len(srv.received()))
	require.Len(t, srv.received(), 1, "result = %+v mails = %d", got, len(srv.received()))
}

func TestSecureFalseUsesSTARTTLSWhenOffered(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.starttls = true })
	svc, _, _ := testService(localConfig(srv.port()))

	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})

	require.True(t, got.OK, "result = %+v, starttls seen = %v", got, srv.seen("STARTTLS"))
	require.True(t, srv.seen("STARTTLS"), "result = %+v, starttls seen = %v", got, srv.seen("STARTTLS"))
}

func TestSecureFalseSendsPlainWhenNotOffered(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, _ := testService(localConfig(srv.port()))
	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h", Text: "t"}})
	require.True(t, got.OK, "result = %+v", got)
	require.False(t, srv.seen("STARTTLS"), "result = %+v", got)
}

func TestCertificatesVerifiedInProduction(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.implicit = true })
	cfg := localConfig(srv.port())
	cfg.Secure = true
	cfg.VerifyCertificates = true
	svc, _, _ := testService(cfg)
	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	require.False(t, got.OK, "self-signed certificate was accepted")
}

func TestAuthLoginWhenPlainNotOffered(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.advertise = "AUTH LOGIN" })
	svc, _, _ := testService(localConfig(srv.port()))
	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	require.True(t, got.OK, "result = %+v", got)
	assert.True(t, srv.seen("AUTH LOGIN"), "AUTH LOGIN not used")
}

// Credentials are configured but the server offers no AUTH: go-mail fails
// the delivery instead of silently sending unauthenticated mail (the old
// stack sent it plain). Without credentials the send stays unauthenticated.
func TestFailsWhenServerDoesNotAdvertiseConfiguredAuth(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(s *fakeServer) { s.advertise = "" })
	svc, _, _ := testService(localConfig(srv.port()))
	got := svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	require.False(t, got.OK, "result = %+v", got)
	require.False(t, srv.seen("AUTH"), "result = %+v", got)
	cfg := localConfig(srv.port())
	cfg.User, cfg.Pass = "", ""
	svc, _, _ = testService(cfg)
	got = svc.Send(context.Background(), Message{To: "a@example.com", Content: Content{Subject: "s", HTML: "h"}})
	require.True(t, got.OK, "unauthenticated result = %+v", got)
	require.False(t, srv.seen("AUTH"), "unauthenticated result = %+v", got)
}

func TestVerifyConnection(t *testing.T) {
	t.Parallel()
	srv := startFakeServer(t, func(*fakeServer) {})
	svc, _, logs := testService(localConfig(srv.port()))
	assert.True(t, svc.Verify(context.Background()), "verify failed: %s", logs.String())
	assert.Contains(t, logs.String(), "SMTP connection verified successfully", "verify failed: %s", logs.String())
	down, _, logs := testService(localConfig(1))
	assert.False(t, down.Verify(context.Background()), "verify on a closed port: %s", logs.String())
	assert.Contains(t, logs.String(), "SMTP connection verification failed", "verify on a closed port: %s", logs.String())
	off, _, logs := testService(Config{})
	assert.True(t, off.Verify(context.Background()), "verify unconfigured: %s", logs.String())
	assert.Contains(t, logs.String(), "SMTP connection verification skipped (SMTP not configured)", "verify unconfigured: %s", logs.String())
}
