package logging_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func TestRedactEmails(t *testing.T) {
	got := logging.RedactEmails(`to a.b+c@example.com, cc "o'neil@mail.example.org"`)
	if got != `to [redacted-email], cc "[redacted-email]"` {
		t.Errorf("got %q", got)
	}
	if got := logging.RedactEmails("connection refused"); got != "connection refused" {
		t.Errorf("text without an address changed: %q", got)
	}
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
	if database != (logging.SerializedError{Name: "DatabaseError", Code: "23505", Message: "DatabaseError"}) {
		t.Errorf("database error keeps only name and code: %+v", database)
	}

	transport := logging.SerializeError(transportError{"No recipients: canary@example.com"})
	want := logging.SerializedError{Name: "TransportError", Code: "EENVELOPE", Message: "No recipients: [redacted-email]"}
	if transport != want {
		t.Errorf("transport error: %+v", transport)
	}

	plain := logging.SerializeError(errors.New("boom"))
	if plain != (logging.SerializedError{Name: "Error", Message: "boom"}) {
		t.Errorf("plain error: %+v", plain)
	}

	long := logging.SerializeError(errors.New(strings.Repeat("x", 500)))
	if len([]rune(long.Message)) != 301 || !strings.HasSuffix(long.Message, "…") {
		t.Errorf("long message has %d runes", len([]rune(long.Message)))
	}
}

func TestLineShape(t *testing.T) {
	capture := logtest.Start(t)
	logging.New("test-context").Info("test message", zap.String("task", "cleanup"), zap.Int("duration", 12))

	entry := capture.Entries(t)[0]
	if entry["level"] != "info" || entry["msg"] != "test message" || entry["logger"] != "test-context" ||
		entry["task"] != "cleanup" || entry["duration"] != float64(12) {
		t.Errorf("entry: %v", entry)
	}
	if _, ok := entry["pid"]; ok {
		t.Errorf("pid must not be logged: %v", entry)
	}
	if _, ok := entry["hostname"]; ok {
		t.Errorf("hostname must not be logged: %v", entry)
	}
	if ts, ok := entry["ts"].(string); !ok {
		t.Errorf("ts is not a string: %v", entry["ts"])
	} else if _, err := time.Parse(time.RFC3339, ts); err != nil {
		t.Errorf("ts is not RFC3339: %v", ts)
	}
	if caller, ok := entry["caller"].(string); !ok || !strings.Contains(caller, "logging_test.go") {
		t.Errorf("caller: %v", entry["caller"])
	}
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
	if !reflect.DeepEqual(levels, []any{"debug", "warn", "error", "fatal"}) {
		t.Errorf("levels: %v", levels)
	}

	restore := logging.SetLevel(zapcore.WarnLevel)
	defer restore()
	if logger.Core().Enabled(zapcore.InfoLevel) || !logger.Core().Enabled(zapcore.WarnLevel) {
		t.Error("the minimum level is not honored")
	}
}

func TestTraceLevel(t *testing.T) {
	capture := logtest.Start(t)
	restore := logging.SetLevel(logging.LevelTrace)
	defer restore()
	logging.New("levels").Log(logging.LevelTrace, "t")

	entries := capture.Entries(t)
	if len(entries) != 1 || entries[0]["level"] != "trace" {
		t.Errorf("trace entry: %v", entries)
	}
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
	if strings.Contains(output, "canary") || !strings.Contains(output, "[redacted]") {
		t.Errorf("personal data leaked: %s", output)
	}
	entry := capture.Entries(t)[0]
	nested := entry["nested"].(map[string]any)
	if entry["email"] != "[redacted]" || nested["to"] != "[redacted]" || entry["user_id"] != "user-1" {
		t.Errorf("entry: %v", entry)
	}
	if nested["deep"].(map[string]any)["token"] != "kept-two-levels-down" {
		t.Errorf("only the top level and one level below are censored: %v", nested)
	}
	if entry["group"].(map[string]any)["password"] != "[redacted]" {
		t.Errorf("group: %v", entry["group"])
	}
}

func TestSerializesErrors(t *testing.T) {
	capture := logtest.Start(t)
	logger := logging.New("test")
	logger.Error("x", zap.Error(errors.New("send to canary@example.com failed")))
	logger.Error("y", zap.String("error", "canary@example.com"))

	output := capture.String()
	if strings.Contains(output, "canary@example.com") || !strings.Contains(output, "[redacted-email]") {
		t.Errorf("error message was not redacted: %s", output)
	}
	entries := capture.Entries(t)
	wantError := map[string]any{"name": "Error", "message": "send to [redacted-email] failed"}
	if !reflect.DeepEqual(entries[0]["error"], wantError) {
		t.Errorf("error: %v", entries[0]["error"])
	}
	wantNonError := map[string]any{"name": "NonError", "message": "string"}
	if !reflect.DeepEqual(entries[1]["error"], wantNonError) {
		t.Errorf("non-error: %v", entries[1]["error"])
	}
}

func TestCensorsNameButKeepsErrorName(t *testing.T) {
	capture := logtest.Start(t)
	logging.New("test").Warn("x",
		zap.String("name", "Jan Kowalski"),
		zap.Any("user", map[string]any{"name": "Anna Nowak", "id": "u1"}),
		zap.Error(errors.New("boom")),
	)

	output := capture.String()
	if strings.Contains(output, "Jan Kowalski") || strings.Contains(output, "Anna Nowak") {
		t.Errorf("a name leaked: %s", output)
	}
	entry := capture.Entries(t)[0]
	user := entry["user"].(map[string]any)
	if entry["name"] != "[redacted]" || user["name"] != "[redacted]" || user["id"] != "u1" {
		t.Errorf("name fields must stay redacted: %v", entry)
	}
	if entry["error"].(map[string]any)["name"] != "Error" {
		t.Errorf("the error type name must be kept: %v", entry["error"])
	}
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

	if len(extra.state.entries) != 1 || extra.state.entries[0].Message != "hello" {
		t.Fatalf("entries: %+v", extra.state.entries)
	}
	got := map[string]zapcore.Field{}
	for _, field := range extra.state.fields {
		got[field.Key] = field
	}
	if extra.state.entries[0].LoggerName != "fan-out" || got["email"].String != "[redacted]" {
		t.Errorf("fields: %v (logger %q)", got, extra.state.entries[0].LoggerName)
	}
	// The ported stdlib bridge records the same way through the core.
	if got["count"].Integer != 2 {
		t.Errorf("count: %v", got["count"])
	}
	correlations := 0
	for _, field := range extra.state.fields {
		if _, isContext := field.Interface.(context.Context); isContext {
			correlations++
		}
	}
	if correlations != 1 {
		t.Errorf("exactly one correlation context field must reach the extra core, got %d: %+v", correlations, extra.state.fields)
	}
}
