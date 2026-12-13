package logging

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type codedError struct{}

func (codedError) Error() string     { return "database exploded for jan@example.com" }
func (codedError) ErrorName() string { return "DatabaseError" }
func (codedError) ErrorCode() string { return "deadlock" }
func (codedError) Detail() []string  { return nil }

type failingMarshaler struct{}

func (failingMarshaler) MarshalLogObject(zapcore.ObjectEncoder) error { return errors.New("nope") }
func (failingMarshaler) MarshalLogArray(zapcore.ArrayEncoder) error   { return errors.New("nope") }

type fullMarshaler struct{}

func (fullMarshaler) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	enc.AddString("name", "secret@example.com")
	enc.AddInt("n", 3)
	enc.AddBool("ok", true)
	enc.AddReflected("obj", map[string]any{"token": "abc", "keep": 1})
	return enc.AddArray("arr", fullArrayMarshaler{})
}

type fullArrayMarshaler struct{}

func (fullArrayMarshaler) MarshalLogArray(enc zapcore.ArrayEncoder) error {
	enc.AppendBool(true)
	enc.AppendInt(1)
	enc.AppendUint(2)
	enc.AppendByteString([]byte("bytes"))
	enc.AppendComplex128(1i)
	enc.AppendComplex64(1i)
	enc.AppendDuration(time.Second)
	enc.AppendFloat64(1.5)
	enc.AppendFloat32(2.5)
	enc.AppendInt64(3)
	enc.AppendInt32(4)
	enc.AppendInt16(5)
	enc.AppendInt8(6)
	enc.AppendString("s")
	enc.AppendTime(time.Unix(0, 0).UTC())
	enc.AppendUint64(7)
	enc.AppendUint32(8)
	enc.AppendUint16(9)
	enc.AppendUint8(10)
	enc.AppendUintptr(11)
	enc.AppendReflected(map[string]int{"a": 1})
	return nil
}

func TestFilterFieldBranches(t *testing.T) {
	t.Parallel()
	cases := []zapcore.Field{
		zap.Error(codedError{}),
		zap.Any("error", "plain string failure"),
		zap.String("email", "jan@example.com"),
		zap.String("keep", "v"),
		zap.Time("at", time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)),
		{Key: "atFull", Type: zapcore.TimeFullType, Interface: time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)},
		{Key: "atFullBad", Type: zapcore.TimeFullType, Interface: "not-a-time"},
		zap.Any("reflectedErr", codedError{}),
		zap.Any("reflectedCtx", context.Background()),
		zap.Any("obj", map[string]any{"token": "abc", "n": 1.5, "list": []int{1, 2}}),
		zap.Any("num", 42),
		zap.Any("nothing", nil),
		zap.Any("raw", json.RawMessage(`{"a":1}`)),
		zap.Object("nested", fullMarshaler{}),
		zap.Inline(fullMarshaler{}),
		zap.Namespace("ns"),
		zap.String("durationKey", "x"),
		{Key: "dur", Type: zapcore.DurationType, Integer: int64(time.Second)},
	}
	for _, field := range cases {
		filtered := filterField(field, 0)
		_ = filtered
		filterField(field, 2)
	}
	// Depth beyond the censor limit still serializes errors.
	got := filterField(zap.Error(codedError{}), 3)
	assert.Equal(t, zapcore.ObjectMarshalerType, got.Type, "deep error field type = %v", got.Type)
	// Inline marshaler that fails falls through unchanged.
	failed := filterField(zap.Inline(failingMarshaler{}), 0)
	assert.Equal(t, zapcore.InlineMarshalerType, failed.Type, "failed inline type = %v", failed.Type)
	// Object field with a failing marshaler becomes [unserializable].
	broken := objectField(zap.Object("broken", failingMarshaler{}), 1)
	assert.Equal(t, "[unserializable]", broken.String, "broken object = %+v", broken)
	// Object field whose value is not a marshaler passes through.
	notMarshaler := objectField(zapcore.Field{Key: "x", Type: zapcore.ObjectMarshalerType, Interface: "str"}, 1)
	assert.Equal(t, "str", notMarshaler.Interface, "not marshaler = %+v", notMarshaler)
}

func TestFilterFieldsAndJSValues(t *testing.T) {
	t.Parallel()
	got := filterFields(nil, 0)
	assert.Nil(t, got, "empty = %v", got)
	got = filterFields([]zapcore.Field{}, 0)
	assert.Nil(t, got, "empty slice = %v", got)
	for _, field := range []zapcore.Field{
		zap.String("s", "text"),
		zap.ByteString("bs", []byte("bytes")),
		zap.Bool("b", true),
		zap.Int64("i64", 1),
		zap.Int32("i32", 1),
		zap.Int16("i16", 1),
		zap.Int8("i8", 1),
		zap.Uint64("u64", 1),
		zap.Uint32("u32", 1),
		zap.Uint16("u16", 1),
		zap.Uint8("u8", 1),
		zap.Uintptr("up", 1),
		zap.Float64("f64", 1.5),
		zap.Float32("f32", 1.5),
		zap.Any("other", []int{1}),
		zap.String("error", "boom as string"),
		zap.Int("error", 7),
	} {
		_ = fieldJSValue(field)
		serializedErrorField(field)
	}
}

func TestReflectAndDecodedFields(t *testing.T) {
	t.Parallel()
	for _, raw := range []string{
		`"text"`, `true`, `7`, `1.5`, `1e3`, `null`, `[1,2]`, `{"a":1}`, ``,
	} {
		decodedField("k", json.RawMessage(raw))
	}
	// Unmarshalable reflected values become [unserializable].
	got := reflectField(zap.Any("ch", make(chan int)), 0)
	assert.Equal(t, "[unserializable]", got.String, "chan field = %+v", got)
	// Non-object reflected values pass through.
	got = reflectField(zap.Any("n", 42), 0)
	assert.Equal(t, "n", got.Key, "number field = %+v", got)
	// RawMessage passes through untouched.
	raw := zap.Any("raw", json.RawMessage(`{"a":1}`))
	got = reflectField(raw, 0)
	assert.Equal(t, "raw", got.Key, "raw field = %+v", got)
	// Nil interface passes through.
	nilField := zapcore.Field{Key: "nil", Type: zapcore.ReflectType, Interface: nil}
	got = reflectField(nilField, 0)
	assert.Equal(t, "nil", got.Key, "nil field = %+v", got)
}

func TestSplitContext(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	fields := []zapcore.Field{
		zap.Any("ctx", ctx),
		zap.String("keep", "v"),
		{Key: "nilctx", Type: zapcore.ReflectType, Interface: nil},
	}
	clean, gotCtx := splitContext(fields)
	assert.NotNil(t, gotCtx, "context not extracted")
	assert.NotEqual(t, 0, len(clean), "clean fields empty")
	// A field whose interface is nil is not a context and stays.
	clean2, ctx2 := splitContext([]zapcore.Field{{Key: "ctx", Type: zapcore.ReflectType, Interface: nil}})
	assert.Equal(t, 1, len(clean2), "nil interface field = %v ctx %v", clean2, ctx2)
	assert.Nil(t, ctx2, "nil interface field = %v ctx %v", clean2, ctx2)
}
