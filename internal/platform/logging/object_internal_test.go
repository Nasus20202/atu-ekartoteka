package logging

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

type fakeArrayMarshaler struct{ err error }

func (m fakeArrayMarshaler) MarshalLogArray(enc zapcore.ArrayEncoder) error {
	enc.AppendString("a")
	enc.AppendInt64(2)
	return m.err
}

type fakeObjectMarshaler struct{ err error }

func (m fakeObjectMarshaler) MarshalLogObject(enc zapcore.ObjectEncoder) error {
	enc.AddString("k", "v")
	return m.err
}

func TestRecordingEncoderAddsEveryKind(t *testing.T) {
	t.Parallel()
	enc := &recordingEncoder{}
	enc.AddBinary("bin", []byte{1})
	enc.AddByteString("bs", []byte("x"))
	enc.AddBool("b", true)
	enc.AddComplex128("c128", 1+2i)
	enc.AddComplex64("c64", 1+2i)
	enc.AddDuration("d", time.Second)
	enc.AddFloat64("f64", 1.5)
	enc.AddFloat32("f32", 2.5)
	enc.AddInt("i", -1)
	enc.AddInt64("i64", -2)
	enc.AddInt32("i32", -3)
	enc.AddInt16("i16", -4)
	enc.AddInt8("i8", -5)
	enc.AddString("s", "text")
	enc.AddTime("t", time.Unix(0, 0).UTC())
	enc.AddUint("u", 1)
	enc.AddUint64("u64", 2)
	enc.AddUint32("u32", 3)
	enc.AddUint16("u16", 4)
	enc.AddUint8("u8", 5)
	enc.AddUintptr("up", 6)
	err := enc.AddReflected("r", map[string]int{"a": 1})
	assert.NoError(t, err, "AddReflected: %v", err)
	err = enc.AddArray("arr", fakeArrayMarshaler{})
	assert.NoError(t, err, "AddArray: %v", err)
	err = enc.AddArray("arr-nil", nil)
	assert.NoError(t, err, "AddArray nil: %v", err)
	err = enc.AddObject("obj", fakeObjectMarshaler{})
	assert.NoError(t, err, "AddObject: %v", err)
	err = enc.AddObject("obj-nil", nil)
	assert.NoError(t, err, "AddObject nil: %v", err)
	enc.OpenNamespace("ns")
	enc.AddString("inner", "x")

	assert.NotEqual(t, 0, len(enc.fields), "no fields recorded")
}

func TestRecordingEncoderPropagatesMarshalerErrors(t *testing.T) {
	t.Parallel()
	enc := &recordingEncoder{}
	boom := errors.New("boom")
	err := enc.AddArray("arr", fakeArrayMarshaler{err: boom})
	assert.True(t, errors.Is(err, boom), "AddArray err = %v", err)
	err = enc.AddObject("obj", fakeObjectMarshaler{err: boom})
	assert.True(t, errors.Is(err, boom), "AddObject err = %v", err)
}

func TestContextFieldsCarryRequestAndUser(t *testing.T) {
	t.Parallel()
	ctx := WithUserID(WithRequestID(context.Background(), "req-1"), "user-1")
	fields := contextFields(ctx)
	require.Equal(t, 2, len(fields), "fields = %v", fields)
	var nilContext context.Context
	got := contextFields(nilContext)
	assert.Nil(t, got, "nil ctx fields = %v", got)
}

type fakePrimitiveEncoder struct {
	zapcore.PrimitiveArrayEncoder
	ints []int64
}

func (e *fakePrimitiveEncoder) AppendInt64(v int64) { e.ints = append(e.ints, v) }

func TestEncodeDurationMillis(t *testing.T) {
	t.Parallel()
	enc := &fakePrimitiveEncoder{}
	encodeDurationMillis(1500*time.Microsecond, enc)
	encodeDurationMillis(0, enc)
	assert.Equal(t, 2, len(enc.ints), "encoded = %v, want [1 0] (millis, truncated)", enc.ints)
	assert.Equal(t, int64(1), enc.ints[0], "encoded = %v, want [1 0] (millis, truncated)", enc.ints)
	assert.Equal(t, int64(0), enc.ints[1], "encoded = %v, want [1 0] (millis, truncated)", enc.ints)
}
