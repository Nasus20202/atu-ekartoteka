package gateway_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/nasus20202/atu-ekartoteka/internal/auth/gateway"
)

const mockURL = "http://localhost:4910/turnstile/siteverify"

type record struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	Codes any    `json:"errorCodes"`
	Err   any    `json:"error"`
}

func newGateway(cfg gateway.Config) (*gateway.Turnstile, *bytes.Buffer) {
	var buf bytes.Buffer
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	core := zapcore.NewCore(zapcore.NewJSONEncoder(encCfg), zapcore.AddSync(&buf), zapcore.DebugLevel)
	return gateway.NewTurnstile(cfg, zap.New(core)), &buf
}

func records(t *testing.T, buf *bytes.Buffer) []record {
	t.Helper()
	var out []record
	for line := range strings.SplitSeq(strings.TrimSpace(buf.String()), "\n") {
		if line == "" {
			continue
		}
		var r record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

func server(t *testing.T, body string, seen *url.Values, method *string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		if seen != nil {
			*seen = r.PostForm
		}
		if method != nil {
			*method = r.Method + " " + r.Header.Get("Content-Type")
		}
		_, _ = w.Write([]byte(body)) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter -- test stub body
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestEnabled(t *testing.T) {
	cases := []struct {
		site, secret string
		want         bool
	}{{"site", "secret", true}, {"site", "", false}, {"", "secret", false}, {"", "", false}}
	for _, c := range cases {
		g, _ := newGateway(gateway.Config{SiteKey: c.site, SecretKey: c.secret})
		if g.Enabled() != c.want || g.Config().Enabled != c.want {
			t.Errorf("%+v: enabled = %v", c, g.Enabled())
		}
	}
	g, _ := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret"})
	if cfg := g.Config(); cfg.SiteKey == nil || *cfg.SiteKey != "site" {
		t.Errorf("config = %+v", cfg)
	}
	g, _ = newGateway(gateway.Config{})
	if raw, _ := json.Marshal(g.Config()); string(raw) != `{"siteKey":null,"enabled":false}` {
		t.Errorf("disabled config JSON = %s", raw)
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := map[string]string{"TURNSTILE_SITE_KEY": "s", "TURNSTILE_SECRET_KEY": "k", "TURNSTILE_VERIFY_URL": "http://x"}
	cfg := gateway.ConfigFromEnv(func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	if cfg.SiteKey != "s" || cfg.SecretKey != "k" || cfg.VerifyURL != "http://x" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestVerify(t *testing.T) {
	cases := []struct {
		name, body string
		want       bool
		codes      any
	}{
		{"success", `{"success":true}`, true, nil},
		{"failure", `{"success":false}`, false, nil},
		{"error codes", `{"success":false,"error-codes":["invalid-input-response"]}`, false, []any{"invalid-input-response"}},
		{"missing success", `{}`, false, nil},
	}
	for _, c := range cases {
		var form url.Values
		var method string
		g, buf := newGateway(gateway.Config{SiteKey: "site", SecretKey: "se cret&", VerifyURL: server(t, c.body, &form, &method)})
		if got := g.Verify(context.Background(), "token value+"); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
		if form.Get("secret") != "se cret&" || form.Get("response") != "token value+" || method != "POST application/x-www-form-urlencoded" {
			t.Errorf("%s: request = %v %s", c.name, form, method)
		}
		recs := records(t, buf)
		if c.want && len(recs) != 0 {
			t.Errorf("%s: unexpected logs %v", c.name, recs)
		}
		if !c.want && (len(recs) != 1 || recs[0].Msg != "Turnstile verification failed" || recs[0].Level != "WARN") {
			t.Errorf("%s: logs = %+v", c.name, recs)
		}
		if !c.want && len(recs) == 1 && !equalJSON(recs[0].Codes, c.codes) {
			t.Errorf("%s: codes = %v", c.name, recs[0].Codes)
		}
		if strings.Contains(buf.String(), "token value") {
			t.Errorf("%s: token logged", c.name)
		}
	}
}

func equalJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return bytes.Equal(x, y)
}

func TestVerifyDisabledSkips(t *testing.T) {
	g, buf := newGateway(gateway.Config{SiteKey: "site"})
	if !g.Verify(context.Background(), "token") {
		t.Error("a disabled gateway must accept")
	}
	if r := records(t, buf); len(r) != 1 || r[0].Msg != "Turnstile is not configured; skipping verification" || r[0].Level != "INFO" {
		t.Errorf("logs = %+v", r)
	}
}

func TestVerifyMissingToken(t *testing.T) {
	g, buf := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret", VerifyURL: "http://127.0.0.1:1"})
	if g.Verify(context.Background(), "") {
		t.Error("missing token must fail")
	}
	if r := records(t, buf); len(r) != 1 || r[0].Msg != "No turnstile token provided" || r[0].Level != "WARN" {
		t.Errorf("logs = %+v", r)
	}
}

func TestVerifyFailsClosed(t *testing.T) {
	notJSON := server(t, `<html>`, nil, nil)
	null := server(t, `null`, nil, nil)
	refused := httptest.NewServer(nil)
	refusedURL := refused.URL
	refused.Close()
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(slow.Close)
	t.Cleanup(func() { close(release) })
	cases := []struct{ name, url string }{{"not JSON", notJSON}, {"null body", null}, {"unreachable", refusedURL}, {"timeout", slow.URL}, {"bad URL", "://bad"}}
	for _, c := range cases {
		g, buf := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: c.url, Client: &http.Client{Timeout: 100 * time.Millisecond}})
		if g.Verify(context.Background(), "token") {
			t.Errorf("%s: must fail closed", c.name)
		}
		if r := records(t, buf); len(r) != 1 || r[0].Msg != "Error while verifying turnstile token" || r[0].Level != "ERROR" || r[0].Err == nil {
			t.Errorf("%s: logs = %+v", c.name, r)
		}
	}
}

func TestVerifyNon2xxFailsClosed(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusInternalServerError, http.StatusFound} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"success":true}`))
		}))
		g, buf := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: srv.URL, Client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}})
		if g.Verify(context.Background(), "token") {
			t.Errorf("status %d with success:true must fail closed", status)
		}
		if r := records(t, buf); len(r) != 1 || r[0].Level != "ERROR" {
			t.Errorf("status %d: logs = %+v", status, r)
		}
		srv.Close()
	}
}

func TestVerifyContextCancelled(t *testing.T) {
	g, _ := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: server(t, `{"success":true}`, nil, nil)})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if g.Verify(ctx, "token") {
		t.Error("a cancelled request must fail closed")
	}
}

func TestDefaultVerifyURL(t *testing.T) {
	var got string
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r.URL.String()
		return &http.Response{StatusCode: 200, Body: http.NoBody, Header: http.Header{}, Request: r}, nil
	})
	g, _ := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", Client: &http.Client{Transport: rt}})
	g.Verify(context.Background(), "token")
	if got != "https://challenges.cloudflare.com/turnstile/v0/siteverify" {
		t.Errorf("posted to %q", got)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestLocalMock(t *testing.T) {
	res, err := http.Get("http://localhost:4910/health")
	if err != nil {
		t.Skip("the mock server is not running")
	}
	_ = res.Body.Close()
	g, _ := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: mockURL})
	for token, want := range map[string]bool{"mock-valid-token": true, "XXXX.DUMMY.TOKEN.XXXX": true, "mock-invalid-token": false, "other": false} {
		if got := g.Verify(context.Background(), token); got != want {
			t.Errorf("%s: got %v", token, got)
		}
	}
}

func TestVerifyRejectsNonBooleanSuccess(t *testing.T) {
	for _, body := range []string{`{"success":1}`, `{"success":"no"}`, `[]`} {
		g, _ := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret", VerifyURL: server(t, body, &url.Values{}, new(string))})
		if g.Verify(context.Background(), "token") {
			t.Errorf("body %s: non-boolean success must not pass", body)
		}
	}
}

func TestNewTurnstileDefaults(t *testing.T) {
	client := gateway.NewTurnstile(gateway.Config{}, nil)
	if client == nil {
		t.Fatal("gateway must be built")
	}
	if client.Enabled() {
		t.Error("empty config must be disabled")
	}
	if client.Config().Enabled {
		t.Error("disabled gateway must not advertise a widget")
	}
	configured := gateway.NewTurnstile(gateway.Config{SiteKey: "site", SecretKey: "secret"}, zap.NewNop())
	if !configured.Enabled() || configured.Config().SiteKey == nil || *configured.Config().SiteKey != "site" {
		t.Errorf("configured = %+v", configured.Config())
	}
}
