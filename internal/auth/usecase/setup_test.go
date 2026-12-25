package usecase_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/stretchr/testify/require"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/auth"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/store"
	"github.com/nasus20202/atu-ekartoteka/internal/auth/usecase"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/database/dbtest"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/email"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/telemetry"
	userstore "github.com/nasus20202/atu-ekartoteka/internal/users/store"
)

func TestMain(m *testing.M) { dbtest.Main(m) }

type sent struct{ kind, to, token, name, detail string }

type fakeMail struct {
	mu   sync.Mutex
	sent []sent
	fail bool
}

func (m *fakeMail) record(s sent) email.Result {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, s)
	if m.fail {
		return email.Result{Reason: email.ReasonSendFailed}
	}
	return email.Result{OK: true, Delivery: email.DeliverySent}
}

func (m *fakeMail) SendVerification(_ context.Context, to, token, name string) email.Result {
	return m.record(sent{"verification", to, token, name, ""})
}

func (m *fakeMail) SendPasswordReset(_ context.Context, to, token, name string) email.Result {
	return m.record(sent{"reset", to, token, name, ""})
}

func (m *fakeMail) SendNewUserNotificationToAdmin(_ context.Context, admin, userEmail, userName, date string) email.Result {
	return m.record(sent{"admin", admin, "", userName, userEmail + " " + date})
}

func (m *fakeMail) of(kind string) []sent {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []sent
	for _, s := range m.sent {
		if s.kind == kind {
			out = append(out, s)
		}
	}
	return out
}

type fakeTurnstile struct{ enabled bool }

func (t fakeTurnstile) Enabled() bool { return t.enabled }
func (t fakeTurnstile) Verify(_ context.Context, token string) bool {
	return !t.enabled || token == "valid"
}

type fakeMetrics struct {
	mu     sync.Mutex
	events []string
}

func (m *fakeMetrics) add(format string, args ...any) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, fmt.Sprintf(format, args...))
}

func (m *fakeMetrics) RecordLogin(_ context.Context, p telemetry.AuthProvider, r telemetry.AuthResult, reason telemetry.LoginFailureReason) {
	m.add("login %s %s %s", p, r, reason)
}

func (m *fakeMetrics) RecordRegistration(_ context.Context, p telemetry.AuthProvider, r telemetry.AuthResult) {
	m.add("registration %s %s", p, r)
}

func (m *fakeMetrics) RecordPasswordReset(_ context.Context, r telemetry.AuthResult) {
	m.add("reset %s", r)
}

func (m *fakeMetrics) RecordEmailVerification(_ context.Context, r telemetry.AuthResult) {
	m.add("verification %s", r)
}

func (m *fakeMetrics) String() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return strings.Join(m.events, "; ")
}

var testNow = time.Date(2026, 12, 12, 9, 5, 0, 0, time.UTC)

type env struct {
	*usecase.Service
	db      *database.DB
	mail    *fakeMail
	metrics *fakeMetrics
	logs    *bytes.Buffer
	later   []func(context.Context)
	now     time.Time
}

func newEnv(t *testing.T, turnstile bool) *env {
	t.Helper()
	db := dbtest.New(t).DB
	e := &env{db: db, mail: &fakeMail{}, metrics: &fakeMetrics{}, logs: &bytes.Buffer{}, now: testNow}
	var logMu sync.Mutex
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.Lock(lockedWriter{&logMu, e.logs}), zapcore.DebugLevel)
	e.Service = &usecase.Service{
		Users: userstore.NewUsers(db), Tokens: store.NewTokens(db), Mail: e.mail,
		Turnstile: fakeTurnstile{enabled: turnstile}, Metrics: e.metrics,
		Logger:            func(module string) *zap.Logger { return zap.New(core).With(zap.String("context", module)) },
		Now:               func() time.Time { return e.now },
		TotpEncryptionKey: "MDEyMzQ1Njc4OWFiY2RlZjAxMjM0NTY3ODlhYmNkZWY=",
		Later:             func(_ context.Context, task func(context.Context)) { e.later = append(e.later, task) },
	}
	return e
}

func (e *env) runLater() {
	for _, task := range e.later {
		task(context.Background())
	}
	e.later = nil
}

type lockedWriter struct {
	mu *sync.Mutex
	w  *bytes.Buffer
}

func (l lockedWriter) Sync() error { return nil }

func (l lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// addUser inserts an account directly and returns its id.
func (e *env) addUser(t *testing.T, email, password, role, method string, mustChange bool) string {
	t.Helper()
	var hash *string
	if password != "" {
		h, err := auth.HashPassword(password)
		require.NoError(t, err)
		hash = &h
	}
	id := "u-" + strings.NewReplacer("@", "-", ".", "-").Replace(email)
	_, err := e.db.Writer().Exec(context.Background(),
		`INSERT INTO "User" (id, email, password, role, status, "authMethod", "mustChangePassword", "updatedAt")
		 VALUES ($1, $2, $3, $4::"UserRole", 'APPROVED', $5::"AuthMethod", $6, now())`,
		id, email, hash, role, method, mustChange)
	require.NoError(t, err)
	return id
}

func (e *env) column(t *testing.T, sql string, args ...any) any {
	t.Helper()
	var value any
	err := e.db.Writer().QueryRow(context.Background(), sql, args...).Scan(&value)
	require.NoError(t, err)
	return value
}

func (e *env) assertLogsOmit(t *testing.T, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		assert.False(t, secret != "" && strings.Contains(e.logs.String(), secret), "the logs contain %q", secret)
	}
}
