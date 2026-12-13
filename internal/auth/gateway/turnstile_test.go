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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		err := json.Unmarshal([]byte(line), &r)
		require.NoError(t, err)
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
		assert.Equal(t, c.want, g.Enabled(), "%+v: enabled = %v", c, g.Enabled())
		assert.Equal(t, c.want, g.Config().Enabled, "%+v: enabled = %v", c, g.Enabled())
	}
	g, _ := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret"})
	cfg := g.Config()
	assert.NotNil(t, cfg.SiteKey, "config = %+v", cfg)
	assert.Equal(t, "site", *cfg.SiteKey, "config = %+v", cfg)
	g, _ = newGateway(gateway.Config{})
	raw, _ := json.Marshal(g.Config())
	assert.Equal(t, `{"siteKey":null,"enabled":false}`, string(raw), "disabled config JSON = %s", raw)
}

func TestConfigFromEnv(t *testing.T) {
	env := map[string]string{"TURNSTILE_SITE_KEY": "s", "TURNSTILE_SECRET_KEY": "k", "TURNSTILE_VERIFY_URL": "http://x"}
	cfg := gateway.ConfigFromEnv(func(k string) (string, bool) { v, ok := env[k]; return v, ok })
	assert.Equal(t, "s", cfg.SiteKey, "cfg = %+v", cfg)
	assert.Equal(t, "k", cfg.SecretKey, "cfg = %+v", cfg)
	assert.Equal(t, "http://x", cfg.VerifyURL, "cfg = %+v", cfg)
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
		got := g.Verify(context.Background(), "token value+")
		assert.Equal(t, c.want, got, "%s: got %v", c.name, got)
		assert.Equal(t, "se cret&", form.Get("secret"), "%s: request = %v %s", c.name, form, method)
		assert.Equal(t, "token value+", form.Get("response"), "%s: request = %v %s", c.name, form, method)
		assert.Equal(t, "POST application/x-www-form-urlencoded", method, "%s: request = %v %s", c.name, form, method)
		recs := records(t, buf)
		assert.False(t, c.want && len(recs) != 0, "%s: unexpected logs %v", c.name, recs)
		assert.False(t, !c.want && (len(recs) != 1 || recs[0].Msg != "Turnstile verification failed" || recs[0].Level != "WARN"), "%s: logs = %+v", c.name, recs)
		if !c.want && len(recs) == 1 {
			assert.Equal(t, c.codes, recs[0].Codes, "%s: codes = %v", c.name, recs[0].Codes)
		}
		assert.False(t, strings.Contains(buf.String(), "token value"), "%s: token logged", c.name)
	}
}

func TestVerifyDisabledSkips(t *testing.T) {
	g, buf := newGateway(gateway.Config{SiteKey: "site"})
	assert.True(t, g.Verify(context.Background(), "token"), "a disabled gateway must accept")
	r := records(t, buf)
	assert.Equal(t, 1, len(r), "logs = %+v", r)
	assert.Equal(t, "Turnstile is not configured; skipping verification", r[0].Msg, "logs = %+v", r)
	assert.Equal(t, "INFO", r[0].Level, "logs = %+v", r)
}

func TestVerifyMissingToken(t *testing.T) {
	g, buf := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret", VerifyURL: "http://127.0.0.1:1"})
	assert.False(t, g.Verify(context.Background(), ""), "missing token must fail")
	r := records(t, buf)
	assert.Equal(t, 1, len(r), "logs = %+v", r)
	assert.Equal(t, "No turnstile token provided", r[0].Msg, "logs = %+v", r)
	assert.Equal(t, "WARN", r[0].Level, "logs = %+v", r)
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
		assert.False(t, g.Verify(context.Background(), "token"), "%s: must fail closed", c.name)
		r := records(t, buf)
		assert.Equal(t, 1, len(r), "%s: logs = %+v", c.name, r)
		assert.Equal(t, "Error while verifying turnstile token", r[0].Msg, "%s: logs = %+v", c.name, r)
		assert.Equal(t, "ERROR", r[0].Level, "%s: logs = %+v", c.name, r)
		assert.NotNil(t, r[0].Err, "%s: logs = %+v", c.name, r)
	}
}

func TestVerifyNon2xxFailsClosed(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusInternalServerError, http.StatusFound} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"success":true}`))
		}))
		g, buf := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: srv.URL, Client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}})
		assert.False(t, g.Verify(context.Background(), "token"), "status %d with success:true must fail closed", status)
		r := records(t, buf)
		assert.Equal(t, 1, len(r), "status %d: logs = %+v", status, r)
		assert.Equal(t, "ERROR", r[0].Level, "status %d: logs = %+v", status, r)
		srv.Close()
	}
}

func TestVerifyContextCancelled(t *testing.T) {
	g, _ := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", VerifyURL: server(t, `{"success":true}`, nil, nil)})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assert.False(t, g.Verify(ctx, "token"), "a cancelled request must fail closed")
}

func TestDefaultVerifyURL(t *testing.T) {
	var got string
	rt := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		got = r.URL.String()
		return &http.Response{StatusCode: 200, Body: http.NoBody, Header: http.Header{}, Request: r}, nil
	})
	g, _ := newGateway(gateway.Config{SiteKey: "s", SecretKey: "k", Client: &http.Client{Transport: rt}})
	g.Verify(context.Background(), "token")
	assert.Equal(t, "https://challenges.cloudflare.com/turnstile/v0/siteverify", got, "posted to %q", got)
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
		got := g.Verify(context.Background(), token)
		assert.Equal(t, want, got, "%s: got %v", token, got)
	}
}

func TestVerifyRejectsNonBooleanSuccess(t *testing.T) {
	for _, body := range []string{`{"success":1}`, `{"success":"no"}`, `[]`} {
		g, _ := newGateway(gateway.Config{SiteKey: "site", SecretKey: "secret", VerifyURL: server(t, body, &url.Values{}, new(string))})
		assert.False(t, g.Verify(context.Background(), "token"), "body %s: non-boolean success must not pass", body)
	}
}

func TestNewTurnstileDefaults(t *testing.T) {
	client := gateway.NewTurnstile(gateway.Config{}, nil)
	require.NotNil(t, client, "gateway must be built")
	assert.False(t, client.Enabled(), "empty config must be disabled")
	assert.False(t, client.Config().Enabled, "disabled gateway must not advertise a widget")
	configured := gateway.NewTurnstile(gateway.Config{SiteKey: "site", SecretKey: "secret"}, zap.NewNop())
	assert.True(t, configured.Enabled(), "configured = %+v", configured.Config())
	assert.NotNil(t, configured.Config().SiteKey, "configured = %+v", configured.Config())
	assert.Equal(t, "site", *configured.Config().SiteKey, "configured = %+v", configured.Config())
}
