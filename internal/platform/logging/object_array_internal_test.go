package logging

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	t.Parallel()
	array := &recordingArray{}
	err := array.AppendArray(nestedArrayMarshaler{})
	require.NoError(t, err)
	require.Len(t, array.values, 1, "values = %+v", array.values)
	nested, ok := array.values[0].([]any)
	require.True(t, ok, "nested = %+v", array.values[0])
	require.Len(t, nested, 9, "nested = %+v", array.values[0])
	object, ok := nested[2].(map[string]any)
	assert.True(t, ok, "object = %+v", nested[2])
	assert.Equal(t, "v", object["k"], "object = %+v", nested[2])
	assert.Equal(t, "plain", nested[4], "scalars = %+v", nested)
	assert.Equal(t, true, nested[5], "scalars = %+v", nested)

	boom := errors.New("boom")
	err = (&recordingArray{}).AppendArray(nestedArrayMarshaler{err: boom})
	require.ErrorIs(t, err, boom, "AppendArray err = %v", err)
	err = (&recordingArray{}).AppendObject(fakeObjectMarshaler{err: boom})
	require.ErrorIs(t, err, boom, "AppendObject err = %v", err)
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
	t.Parallel()
	array := &recordingArray{}
	err := array.AppendObject(richObjectMarshaler{})
	require.NoError(t, err)
	group, ok := array.values[0].(map[string]any)
	require.True(t, ok, "group = %+v", array.values[0])
	checks := map[string]any{
		"s": "text", "bs": "", "bt": true, "bf": false,
		"f64": 1.5, "u64": uint64(7), "u32": uint64(8), "u16": uint64(9), "u8": uint64(10), "up": uint64(11),
		"i64": int64(-3), "dur": int64(1000000000), "ref": "reflected",
	}
	for key, want := range checks {
		assert.Equal(t, want, group[key], "%s = %v (%T), want %v", key, group[key], group[key], want)
	}
	f32, ok := group["f32"].(float32)
	assert.True(t, ok, "f32 = %v", group["f32"])
	assert.InDelta(t, float32(2.5), f32, 1e-9, "f32 = %v", group["f32"])
	inner, ok := group["inner"].(map[string]any)
	assert.True(t, ok, "inner = %+v", group["inner"])
	assert.Equal(t, "v", inner["k"], "inner = %+v", group["inner"])

	// A marshaler that fails inside rawFieldValue yields nil for that field.
	failing := zapcore.Field{
		Key: "bad", Type: zapcore.ObjectMarshalerType,
		Interface: fakeObjectMarshaler{err: errors.New("boom")},
	}
	got := rawFieldValue(failing)
	assert.Nil(t, got, "failing object = %v, want nil", got)
	zeroInt := zapcore.Field{Key: "z", Type: zapcore.Int64Type}
	got = rawFieldValue(zeroInt)
	assert.Nil(t, got, "zero int default = %v, want the nil interface", got)
	floatField := zap.Float64("f", math.Pi)
	got, ok = rawFieldValue(floatField).(float64)
	assert.True(t, ok, "float field = %v", rawFieldValue(floatField))
	assert.InDelta(t, math.Pi, got, 1e-9, "float field = %v", rawFieldValue(floatField))
}

func TestRootCoreEnabledCheckAndSync(t *testing.T) {
	t.Parallel()
	sh := newShared(func(string) string { return "" })
	extraCore, observed := observer.New(zapcore.DebugLevel)
	sh.extras = append(sh.extras, extraCore)
	core := &rootCore{shared: sh}

	assert.True(t, core.Enabled(zapcore.InfoLevel), "info must be enabled")
	logger := zap.New(core)
	logger.Info("through the root core")
	assert.Equal(t, 1, observed.Len(), "extra core entries = %d, want 1", observed.Len())
	checked := core.Check(zapcore.Entry{Level: zapcore.InfoLevel}, &zapcore.CheckedEntry{})
	assert.NotNil(t, checked, "enabled entry must be checked with the core attached")

	disabled := zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	quiet := &rootCore{shared: &shared{level: disabled, jsonCore: zapcore.NewNopCore(), sink: &dynamicWriter{}}}
	assert.False(t, quiet.Enabled(zapcore.DebugLevel), "debug must be disabled on an error-level quiet core")
	zap.New(quiet).Debug("never written")
	if err := core.Sync(); err != nil {
		t.Logf("sync over the test sink: %v (only panics matter here)", err)
	}
	err := quiet.Sync()
	require.NoError(t, err, "quiet sync = %v", err)
}

func TestLevelFromEnvBranches(t *testing.T) {
	t.Parallel()
	get := func(env map[string]string) func(string) string {
		return func(key string) string { return env[key] }
	}
	got := levelFromEnv(get(map[string]string{logLevelEnv: "WARN"}))
	assert.Equal(t, zapcore.WarnLevel, got, "warn = %v", got)
	got = levelFromEnv(get(map[string]string{nodeEnv: development}))
	assert.Equal(t, zapcore.DebugLevel, got, "development = %v", got)
	got = levelFromEnv(get(map[string]string{}))
	assert.Equal(t, zapcore.InfoLevel, got, "default = %v", got)
	got = levelFromEnv(get(map[string]string{logLevelEnv: "bogus", nodeEnv: development}))
	assert.Equal(t, zapcore.DebugLevel, got, "bogus falls back to development = %v", got)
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
	t.Parallel()
	synced := false
	writer := &dynamicWriter{w: syncWriter{synced: &synced}}
	err := writer.Sync()
	require.NoError(t, err, "sync = %v synced=%v", err, synced)
	assert.True(t, synced, "sync = %v synced=%v", err, synced)
	plain := &dynamicWriter{w: discardWriter{}}
	err = plain.Sync()
	require.NoError(t, err, "plain sync = %v", err)

	// An extra core that accepts debug must not enable it below LOG_LEVEL.
	sh := newShared(func(string) string { return "" })
	sh.level = zap.NewAtomicLevelAt(zapcore.ErrorLevel)
	observedCore, _ := observer.New(zapcore.DebugLevel)
	sh.extras = append(sh.extras, observedCore)
	core := &rootCore{shared: sh}
	assert.False(t, core.Enabled(zapcore.InfoLevel), "extra cores must not enable info below LOG_LEVEL")
	assert.True(t, core.Enabled(zapcore.ErrorLevel), "the configured level still enables error")

	// A disabled core returns the entry unchanged.
	quiet := &rootCore{shared: &shared{level: zap.NewAtomicLevelAt(zapcore.ErrorLevel), jsonCore: zapcore.NewNopCore(), sink: &dynamicWriter{}}}
	ce := &zapcore.CheckedEntry{}
	got := quiet.Check(zapcore.Entry{Level: zapcore.DebugLevel}, ce)
	assert.Equal(t, ce, got, "disabled check must return the entry unchanged")
	// A disabled extra core is skipped on write; a failing one joins its error.
	disabledCore, _ := observer.New(zapcore.PanicLevel)
	quiet.shared.extras = append(quiet.shared.extras, disabledCore)
	loud := &shared{level: zap.NewAtomicLevelAt(zapcore.InfoLevel), jsonCore: zapcore.NewNopCore(), sink: &dynamicWriter{}}
	enabled := &rootCore{shared: loud}
	enabled.shared.extras = append(enabled.shared.extras, failingCore{err: errors.New("extra down")})
	err = enabled.Write(zapcore.Entry{Level: zapcore.InfoLevel, Message: "m"}, nil)
	require.Error(t, err, "failing extra core must surface its error")
	err = quiet.Write(zapcore.Entry{Level: zapcore.InfoLevel, Message: "m"}, nil)
	require.NoError(t, err, "disabled extra must be skipped: %v", err)
}

type discardWriter struct{}

func (discardWriter) Write(p []byte) (int, error) { return len(p), nil }
