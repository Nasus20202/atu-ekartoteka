package logging_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/stretchr/testify/assert"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"

	"github.com/stretchr/testify/require"
)

func TestRedactEmails(t *testing.T) {
	got := logging.RedactEmails(`to a.b+c@example.com, cc "o'neil@mail.example.org"`)
	assert.Equal(t, `to [redacted-email], cc "[redacted-email]"`, got, "got %q", got)
	got = logging.RedactEmails("connection refused")
	assert.Equal(t, "connection refused", got, "text without an address changed: %q", got)
}

type pgError struct{}

func (pgError) Error() string    { return `duplicate key: email "canary@example.com"` }
func (pgError) SQLState() string { return "23505" }

type transportError struct{ message string }

func (e transportError) Error() string   { return e.message }
func (transportError) ErrorCode() string { return "EENVELOPE" }
func (transportError) ErrorName() string { return "TransportError" }

func TestSerializeError(t *testing.T) {
	database := logging.SerializeError(pgError{})
	assert.Equal(t, (logging.SerializedError{Name: "DatabaseError", Code: "23505", Message: "DatabaseError"}), database, "database error keeps only name and code: %+v", database)

	transport := logging.SerializeError(transportError{"No recipients: canary@example.com"})
	want := logging.SerializedError{Name: "TransportError", Code: "EENVELOPE", Message: "No recipients: [redacted-email]"}
	assert.Equal(t, want, transport, "transport error: %+v", transport)

	plain := logging.SerializeError(errors.New("boom"))
	assert.Equal(t, (logging.SerializedError{Name: "Error", Message: "boom"}), plain, "plain error: %+v", plain)

	long := logging.SerializeError(errors.New(strings.Repeat("x", 500)))
	assert.Len(t, []rune(long.Message), 301, "long message has %d runes", len([]rune(long.Message)))
	assert.True(t, strings.HasSuffix(long.Message, "…"), "long message has %d runes", len([]rune(long.Message)))
}

func TestLineShape(t *testing.T) {
	capture := logtest.Start(t)
	logging.New("test-context").Info("test message", zap.String("task", "cleanup"), zap.Int("duration", 12))

	entry := capture.Entries(t)[0]
	assert.Equal(t, "info", entry["level"], "entry: %v", entry)
	assert.Equal(t, "test message", entry["msg"], "entry: %v", entry)
	assert.Equal(t, "test-context", entry["logger"], "entry: %v", entry)
	assert.Equal(t, "cleanup", entry["task"], "entry: %v", entry)
	assert.InDelta(t, float64(12), entry["duration"], 1e-9, "entry: %v", entry)
	_, ok := entry["pid"]
	assert.False(t, ok, "pid must not be logged: %v", entry)
	_, ok = entry["hostname"]
	assert.False(t, ok, "hostname must not be logged: %v", entry)
	ts, ok := entry["ts"].(string)
	require.True(t, ok, "ts is not a string: %v", entry["ts"])
	_, err := time.Parse(time.RFC3339, ts)
	require.NoError(t, err, "ts is not RFC3339: %v", ts)
	caller, ok := entry["caller"].(string)
	assert.True(t, ok, "caller: %v", entry["caller"])
	assert.Contains(t, caller, "logging_test.go", "caller: %v", entry["caller"])
}

func TestLevels(t *testing.T) {
	capture := logtest.Start(t)
	logger := logging.New("levels")
	logger.Debug("d")
	logger.Warn("w")
	logger.Error("e")
	logger.Log(logging.LevelFatal, "f")

	levels := []any{}
	for _, entry := range capture.Entries(t) {
		levels = append(levels, entry["level"])
	}
	assert.Equal(t, []any{"debug", "warn", "error", "fatal"}, levels, "levels: %v", levels)

	restore := logging.SetLevel(zapcore.WarnLevel)
	defer restore()
	assert.False(t, logger.Core().Enabled(zapcore.InfoLevel), "the minimum level is not honored")
	assert.True(t, logger.Core().Enabled(zapcore.WarnLevel), "the minimum level is not honored")
}

func TestTraceLevel(t *testing.T) {
	capture := logtest.Start(t)
	restore := logging.SetLevel(logging.LevelTrace)
	defer restore()
	logging.New("levels").Log(logging.LevelTrace, "t")

	entries := capture.Entries(t)
	assert.Len(t, entries, 1, "trace entry: %v", entries)
	assert.Equal(t, "trace", entries[0]["level"], "trace entry: %v", entries)
}

func TestCensorsPersonalFields(t *testing.T) {
	capture := logtest.Start(t)
	logging.New("test").Info("x",
		zap.String("email", "canary@example.com"),
		zap.Any("nested", map[string]any{"to": "canary2@example.com", "deep": map[string]any{"token": "kept-two-levels-down"}}),
		zap.Dict("group", zap.String("password", "canary3")),
		zap.String("user_id", "user-1"),
	)

	output := capture.String()
	assert.NotContains(t, output, "canary", "personal data leaked: %s", output)
	assert.Contains(t, output, "[redacted]", "personal data leaked: %s", output)
	entry := capture.Entries(t)[0]
	nested := entry["nested"].(map[string]any)
	assert.Equal(t, "[redacted]", entry["email"], "entry: %v", entry)
	assert.Equal(t, "[redacted]", nested["to"], "entry: %v", entry)
	assert.Equal(t, "user-1", entry["user_id"], "entry: %v", entry)
	assert.Equal(t, "kept-two-levels-down", nested["deep"].(map[string]any)["token"], "only the top level and one level below are censored: %v", nested)
	assert.Equal(t, "[redacted]", entry["group"].(map[string]any)["password"], "group: %v", entry["group"])
}

func TestSerializesErrors(t *testing.T) {
	capture := logtest.Start(t)
	logger := logging.New("test")
	logger.Error("x", zap.Error(errors.New("send to canary@example.com failed")))
	logger.Error("y", zap.String("error", "canary@example.com"))

	output := capture.String()
	assert.NotContains(t, output, "canary@example.com", "error message was not redacted: %s", output)
	assert.Contains(t, output, "[redacted-email]", "error message was not redacted: %s", output)
	entries := capture.Entries(t)
	wantError := map[string]any{"name": "Error", "message": "send to [redacted-email] failed"}
	assert.Equal(t, wantError, entries[0]["error"], "error: %v", entries[0]["error"])
	wantNonError := map[string]any{"name": "NonError", "message": "string"}
	assert.Equal(t, wantNonError, entries[1]["error"], "non-error: %v", entries[1]["error"])
}

func TestCensorsNameButKeepsErrorName(t *testing.T) {
	capture := logtest.Start(t)
	logging.New("test").Warn("x",
		zap.String("name", "Jan Kowalski"),
		zap.Any("user", map[string]any{"name": "Anna Nowak", "id": "u1"}),
		zap.Error(errors.New("boom")),
	)

	output := capture.String()
	assert.NotContains(t, output, "Jan Kowalski", "a name leaked: %s", output)
	assert.NotContains(t, output, "Anna Nowak", "a name leaked: %s", output)
	entry := capture.Entries(t)[0]
	user := entry["user"].(map[string]any)
	assert.Equal(t, "[redacted]", entry["name"], "name fields must stay redacted: %v", entry)
	assert.Equal(t, "[redacted]", user["name"], "name fields must stay redacted: %v", entry)
	assert.Equal(t, "u1", user["id"], "name fields must stay redacted: %v", entry)
	assert.Equal(t, "Error", entry["error"].(map[string]any)["name"], "the error type name must be kept: %v", entry["error"])
}

type recordingState struct {
	entries []zapcore.Entry
	fields  []zapcore.Field
}

type recordingCore struct {
	state *recordingState
	bound []zapcore.Field
}

func (c *recordingCore) Enabled(zapcore.Level) bool { return true }
func (c *recordingCore) With(fields []zapcore.Field) zapcore.Core {
	next := *c
	next.bound = append(append([]zapcore.Field{}, c.bound...), fields...)
	return &next
}
func (c *recordingCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	c.state.entries = append(c.state.entries, ent)
	c.state.fields = append(append([]zapcore.Field{}, c.bound...), fields...)
	return nil
}
func (c *recordingCore) Sync() error { return nil }
func (c *recordingCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return ce.AddCore(ent, c)
}

func TestAddCoreReceivesSanitizedRecords(t *testing.T) {
	logtest.Start(t)
	earlier := logging.New("fan-out")
	extra := &recordingCore{state: &recordingState{}}
	restore := logging.AddCore(extra)
	defer restore()

	logging.FromContext(context.Background(), earlier).Info("hello",
		zap.String("email", "canary@example.com"), zap.Int("count", 2))

	require.Len(t, extra.state.entries, 1, "entries: %+v", extra.state.entries)
	require.Equal(t, "hello", extra.state.entries[0].Message, "entries: %+v", extra.state.entries)
	got := map[string]zapcore.Field{}
	for _, field := range extra.state.fields {
		got[field.Key] = field
	}
	assert.Equal(t, "fan-out", extra.state.entries[0].LoggerName, "fields: %v (logger %q)", got, extra.state.entries[0].LoggerName)
	assert.Equal(t, "[redacted]", got["email"].String, "fields: %v (logger %q)", got, extra.state.entries[0].LoggerName)
	// The ported stdlib bridge records the same way through the core.
	assert.Equal(t, int64(2), got["count"].Integer, "count: %v", got["count"])
	correlations := 0
	for _, field := range extra.state.fields {
		if _, isContext := field.Interface.(context.Context); isContext {
			correlations++
		}
	}
	assert.Equal(t, 1, correlations, "exactly one correlation context field must reach the extra core, got %d: %+v", correlations, extra.state.fields)
}

func TestAddCoreFollowsConfiguredLevel(t *testing.T) {
	logtest.Start(t)
	restoreLevel := logging.SetLevel(zapcore.InfoLevel)
	defer restoreLevel()
	extra := &recordingCore{state: &recordingState{}}
	restore := logging.AddCore(extra)
	defer restore()

	logger := logging.New("level-gate")
	logger.Debug("probe")
	assert.Empty(t, extra.state.entries, "debug records must not reach extra cores below LOG_LEVEL: %+v", extra.state.entries)

	logger.Info("kept")
	require.Len(t, extra.state.entries, 1, "info records at the configured level must reach extra cores")
	assert.Equal(t, "kept", extra.state.entries[0].Message)
}
