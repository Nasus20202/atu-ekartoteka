package logging

import (
	"errors"
	"math"
	"testing"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

type nestedArrayMarshaler struct{ err error }

func (m nestedArrayMarshaler) MarshalLogArray(enc zapcore.ArrayEncoder) error {
	if err := enc.AppendArray(fakeArrayMarshaler{}); err != nil {
		return err
	}
	if err := enc.AppendArray(nil); err != nil {
		return err
	}
	if err := enc.AppendObject(fakeObjectMarshaler{}); err != nil {
		return err
	}
	if err := enc.AppendObject(nil); err != nil {
		return err
	}
	enc.AppendString("plain")
	enc.AppendBool(true)
	enc.AppendDuration(time.Second)
	enc.AppendTime(time.Unix(0, 0).UTC())
	if err := enc.AppendReflected(map[string]int{"a": 1}); err != nil {
		return err
	}
	return m.err
}

func TestRecordingArrayNestedValues(t *testing.T) {
	array := &recordingArray{}
	if err := array.AppendArray(nestedArrayMarshaler{}); err != nil {
		t.Fatal(err)
	}
	if len(array.values) != 1 {
		t.Fatalf("values = %+v", array.values)
	}
	nested, ok := array.values[0].([]any)
	if !ok || len(nested) != 9 {
		t.Fatalf("nested = %+v", array.values[0])
	}
	object, ok := nested[2].(map[string]any)
	if !ok || object["k"] != "v" {
		t.Errorf("object = %+v", nested[2])
	}
	if nested[4] != "plain" || nested[5] != true {
		t.Errorf("scalars = %+v", nested)
	}

	boom := errors.New("boom")
	if err := (&recordingArray{}).AppendArray(nestedArrayMarshaler{err: boom}); !errors.Is(err, boom) {
		t.Errorf("AppendArray err = %v", err)
	}
	if err := (&recordingArray{}).AppendObject(fakeObjectMarshaler{err: boom}); !errors.Is(err, boom) {
		t.Errorf("AppendObject err = %v", err)
	}
}

type richObjectMarshaler struct{}

func (richObjectMarshaler) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	enc.AddString("s", "text")
	enc.AddByteString("bs", []byte("bytes"))
	enc.AddBool("bt", true)
	enc.AddBool("bf", false)
	enc.AddFloat64("f64", 1.5)
	enc.AddFloat32("f32", 2.5)
	enc.AddUint64("u64", 7)
	enc.AddUint32("u32", 8)
	enc.AddUint16("u16", 9)
	enc.AddUint8("u8", 10)
	enc.AddUintptr("up", 11)
	enc.AddInt64("i64", -3)
	enc.AddDuration("dur", time.Second)
	enc.AddTime("when", time.Unix(0, 0).UTC())
	enc.AddReflected("ref", "reflected")
	return enc.AddObject("inner", fakeObjectMarshaler{})
}

func TestRawFieldValueBranches(t *testing.T) {
	array := &recordingArray{}
	if err := array.AppendObject(richObjectMarshaler{}); err != nil {
		t.Fatal(err)
	}
	group, ok := array.values[0].(map[string]any)
	if !ok {
		t.Fatalf("group = %+v", array.values[0])
	}
	checks := map[string]any{
		"s": "text", "bs": "", "bt": true, "bf": false,
		"f64": 1.5, "u64": uint64(7), "u32": uint64(8), "u16": uint64(9), "u8": uint64(10), "up": uint64(11),
		"i64": int64(-3), "dur": int64(1000000000), "ref": "reflected",
	}
	for key, want := range checks {
		if group[key] != want {
			t.Errorf("%s = %v (%T), want %v", key, group[key], group[key], want)
		}
	}
	if f32, ok := group["f32"].(float32); !ok || f32 != 2.5 {
		t.Errorf("f32 = %v", group["f32"])
	}
	inner, ok := group["inner"].(map[string]any)
	if !ok || inner["k"] != "v" {
		t.Errorf("inner = %+v", group["inner"])
	}

	// A marshaler that fails inside rawFieldValue yields nil for that field.
	failing := zapcore.Field{
		Key: "bad", Type: zapcore.ObjectMarshalerType,
		Interface: fakeObjectMarshaler{err: errors.New("boom")},
	}
	if got := rawFieldValue(failing); got != nil {
		t.Errorf("failing object = %v, want nil", got)
	}
	zeroInt := zapcore.Field{Key: "z", Type: zapcore.Int64Type}
	if got := rawFieldValue(zeroInt); got != nil {
		t.Errorf("zero int default = %v, want the nil interface", got)
	}
	floatField := zap.Float64("f", math.Pi)
	if got, ok := rawFieldValue(floatField).(float64); !ok || got != math.Pi {
		t.Errorf("float field = %v", rawFieldValue(floatField))
	}
}

func TestRootCoreEnabledCheckAndSync(t *testing.T) {
	sh := newShared(func(string) string { return "" })
	extraCore, observed := observer.New(zapcore.DebugLevel)
	sh.extras = append(sh.extras, extraCore)
	core := &rootCore{shared: sh}

	if !core.Enabled(zapcore.InfoLevel) {
		t.Error("info must be enabled")
	}
	logger := zap.New(core)
	logger.Info("through the root core")
	if observed.Len() != 1 {
		t.Errorf("extra core entries = %d, want 1", observed.Len())
	}
	checked := core.Check(zapcore.Entry{Level: zapcore.InfoLevel}, &zapcore.CheckedEntry{})
	if checked == nil {
		t.Error("enabled entry must be checked with the core attached")
	}

	disabled := zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	quiet := &rootCore{shared: &shared{level: disabled, jsonCore: zapcore.NewNopCore(), sink: &dynamicWriter{}}}
	if quiet.Enabled(zapcore.DebugLevel) {
		t.Error("debug must be disabled on an error-level quiet core")
	}
	zap.New(quiet).Debug("never written")
	if err := core.Sync(); err != nil {
		t.Logf("sync over the test sink: %v (only panics matter here)", err)
	}
	if err := quiet.Sync(); err != nil {
		t.Errorf("quiet sync = %v", err)
	}
}

func TestLevelFromEnvBranches(t *testing.T) {
	get := func(env map[string]string) func(string) string {
		return func(key string) string { return env[key] }
	}
	if got := levelFromEnv(get(map[string]string{logLevelEnv: "WARN"})); got != zapcore.WarnLevel {
		t.Errorf("warn = %v", got)
	}
	if got := levelFromEnv(get(map[string]string{nodeEnv: development})); got != zapcore.DebugLevel {
		t.Errorf("development = %v", got)
	}
	if got := levelFromEnv(get(map[string]string{})); got != zapcore.InfoLevel {
		t.Errorf("default = %v", got)
	}
	if got := levelFromEnv(get(map[string]string{logLevelEnv: "bogus", nodeEnv: development})); got != zapcore.DebugLevel {
		t.Errorf("bogus falls back to development = %v", got)
	}
}

type syncWriter struct{ synced *bool }

func (w syncWriter) Write(p []byte) (int, error) { return len(p), nil }
func (w syncWriter) Sync() error                 { *w.synced = true; return nil }

type failingCore struct{ err error }

func (c failingCore) Enabled(zapcore.Level) bool { return true }
func (c failingCore) With([]zapcore.Field) zapcore.Core {
	return c
}
func (c failingCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return ce.AddCore(ent, c)
}
func (c failingCore) Write(zapcore.Entry, []zapcore.Field) error { return c.err }
func (c failingCore) Sync() error                                { return c.err }

func TestRootCoreExtraBranchesAndDynamicWriterSync(t *testing.T) {
	synced := false
	writer := &dynamicWriter{w: syncWriter{synced: &synced}}
	if err := writer.Sync(); err != nil || !synced {
		t.Errorf("sync = %v synced=%v", err, synced)
	}
	plain := &dynamicWriter{w: discardWriter{}}
	if err := plain.Sync(); err != nil {
		t.Errorf("plain sync = %v", err)
	}

	// Only the extra core enables the level.
	sh := newShared(func(string) string { return "" })
	sh.level = zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	observedCore, _ := observer.New(zapcore.DebugLevel)
	sh.extras = append(sh.extras, observedCore)
	core := &rootCore{shared: sh}
	if !core.Enabled(zapcore.InfoLevel) {
		t.Error("extra core must enable info below the json level")
	}
	checked := core.Check(zapcore.Entry{Level: zapcore.InfoLevel}, &zapcore.CheckedEntry{})
	if checked == nil {
		t.Error("checked entry expected")
	}

	// A disabled core returns the entry unchanged.
	quiet := &rootCore{shared: &shared{level: zap.NewAtomicLevelAt(zapcore.ErrorLevel), jsonCore: zapcore.NewNopCore(), sink: &dynamicWriter{}}}
	ce := &zapcore.CheckedEntry{}
	if got := quiet.Check(zapcore.Entry{Level: zapcore.DebugLevel}, ce); got != ce {
		t.Error("disabled check must return the entry unchanged")
	}
	// A disabled extra core is skipped on write; a failing one joins its error.
	disabledCore, _ := observer.New(zapcore.PanicLevel)
	quiet.shared.extras = append(quiet.shared.extras, disabledCore)
	enabled := &rootCore{shared: sh}
	enabled.shared.extras = append(enabled.shared.extras, failingCore{err: errors.New("extra down")})
	if err := enabled.Write(zapcore.Entry{Level: zapcore.InfoLevel, Message: "m"}, nil); err == nil {
		t.Error("failing extra core must surface its error")
	}
	if err := quiet.Write(zapcore.Entry{Level: zapcore.InfoLevel, Message: "m"}, nil); err != nil {
		t.Errorf("disabled extra must be skipped: %v", err)
	}
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
