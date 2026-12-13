package logging

import (
	"math"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// recordingEncoder materializes an ObjectMarshaler into fields so the filter
// can censor keys inside zap.Object and zap.Dict values.
type recordingEncoder struct {
	fields []zapcore.Field
}

func (e *recordingEncoder) AddArray(key string, marshaler zapcore.ArrayMarshaler) error {
	array := &recordingArray{}
	if marshaler != nil {
		if err := marshaler.MarshalLogArray(array); err != nil {
			return err
		}
	}
	e.fields = append(e.fields, zap.Reflect(key, array.values))
	return nil
}

func (e *recordingEncoder) AddObject(key string, marshaler zapcore.ObjectMarshaler) error {
	object := &recordingEncoder{}
	if marshaler != nil {
		if err := marshaler.MarshalLogObject(object); err != nil {
			return err
		}
	}
	e.fields = append(e.fields, zap.Dict(key, object.fields...))
	return nil
}

func (e *recordingEncoder) AddBinary(key string, value []byte) {
	e.fields = append(e.fields, zap.Binary(key, value))
}
func (e *recordingEncoder) AddByteString(key string, value []byte) {
	e.fields = append(e.fields, zap.ByteString(key, value))
}
func (e *recordingEncoder) AddBool(key string, value bool) {
	e.fields = append(e.fields, zap.Bool(key, value))
}
func (e *recordingEncoder) AddComplex128(key string, value complex128) {
	e.fields = append(e.fields, zap.Complex128(key, value))
}
func (e *recordingEncoder) AddComplex64(key string, value complex64) {
	e.fields = append(e.fields, zap.Complex64(key, value))
}
func (e *recordingEncoder) AddDuration(key string, value time.Duration) {
	e.fields = append(e.fields, zap.Duration(key, value))
}
func (e *recordingEncoder) AddFloat64(key string, value float64) {
	e.fields = append(e.fields, zap.Float64(key, value))
}
func (e *recordingEncoder) AddFloat32(key string, value float32) {
	e.fields = append(e.fields, zap.Float32(key, value))
}
func (e *recordingEncoder) AddInt(key string, value int) {
	e.fields = append(e.fields, zap.Int(key, value))
}
func (e *recordingEncoder) AddInt64(key string, value int64) {
	e.fields = append(e.fields, zap.Int64(key, value))
}
func (e *recordingEncoder) AddInt32(key string, value int32) {
	e.fields = append(e.fields, zap.Int32(key, value))
}
func (e *recordingEncoder) AddInt16(key string, value int16) {
	e.fields = append(e.fields, zap.Int16(key, value))
}
func (e *recordingEncoder) AddInt8(key string, value int8) {
	e.fields = append(e.fields, zap.Int8(key, value))
}
func (e *recordingEncoder) AddString(key string, value string) {
	e.fields = append(e.fields, zap.String(key, value))
}
func (e *recordingEncoder) AddTime(key string, value time.Time) {
	e.fields = append(e.fields, zap.Time(key, value))
}
func (e *recordingEncoder) AddUint(key string, value uint) {
	e.fields = append(e.fields, zap.Uint(key, value))
}
func (e *recordingEncoder) AddUint64(key string, value uint64) {
	e.fields = append(e.fields, zap.Uint64(key, value))
}
func (e *recordingEncoder) AddUint32(key string, value uint32) {
	e.fields = append(e.fields, zap.Uint32(key, value))
}
func (e *recordingEncoder) AddUint16(key string, value uint16) {
	e.fields = append(e.fields, zap.Uint16(key, value))
}
func (e *recordingEncoder) AddUint8(key string, value uint8) {
	e.fields = append(e.fields, zap.Uint8(key, value))
}
func (e *recordingEncoder) AddUintptr(key string, value uintptr) {
	e.fields = append(e.fields, zap.Uintptr(key, value))
}
func (e *recordingEncoder) AddReflected(key string, value interface{}) error {
	e.fields = append(e.fields, zap.Reflect(key, value))
	return nil
}
func (e *recordingEncoder) OpenNamespace(key string) {
	e.fields = append(e.fields, zap.Namespace(key))
}

var _ zapcore.ObjectEncoder = (*recordingEncoder)(nil)

// recordingArray materializes an ArrayMarshaler into plain values.
type recordingArray struct {
	values []any
}

func (a *recordingArray) AppendBool(v bool)             { a.values = append(a.values, v) }
func (a *recordingArray) AppendInt(v int)               { a.values = append(a.values, v) }
func (a *recordingArray) AppendUint(v uint)             { a.values = append(a.values, v) }
func (a *recordingArray) AppendByteString(v []byte)     { a.values = append(a.values, string(v)) }
func (a *recordingArray) AppendComplex128(v complex128) { a.values = append(a.values, v) }
func (a *recordingArray) AppendComplex64(v complex64)   { a.values = append(a.values, v) }
func (a *recordingArray) AppendFloat64(v float64)       { a.values = append(a.values, v) }
func (a *recordingArray) AppendFloat32(v float32)       { a.values = append(a.values, v) }
func (a *recordingArray) AppendInt64(v int64)           { a.values = append(a.values, v) }
func (a *recordingArray) AppendInt32(v int32)           { a.values = append(a.values, v) }
func (a *recordingArray) AppendInt16(v int16)           { a.values = append(a.values, v) }
func (a *recordingArray) AppendInt8(v int8)             { a.values = append(a.values, v) }
func (a *recordingArray) AppendString(v string)         { a.values = append(a.values, v) }
func (a *recordingArray) AppendUint64(v uint64)         { a.values = append(a.values, v) }
func (a *recordingArray) AppendUint32(v uint32)         { a.values = append(a.values, v) }
func (a *recordingArray) AppendUint16(v uint16)         { a.values = append(a.values, v) }
func (a *recordingArray) AppendUint8(v uint8)           { a.values = append(a.values, v) }
func (a *recordingArray) AppendUintptr(v uintptr)       { a.values = append(a.values, v) }
func (a *recordingArray) AppendDuration(v time.Duration) {
	a.values = append(a.values, v.Milliseconds())
}
func (a *recordingArray) AppendTime(v time.Time) { a.values = append(a.values, v) }
func (a *recordingArray) AppendArray(m zapcore.ArrayMarshaler) error {
	sub := &recordingArray{}
	if m != nil {
		if err := m.MarshalLogArray(sub); err != nil {
			return err
		}
	}
	a.values = append(a.values, sub.values)
	return nil
}
func (a *recordingArray) AppendObject(m zapcore.ObjectMarshaler) error {
	object := &recordingEncoder{}
	if m != nil {
		if err := m.MarshalLogObject(object); err != nil {
			return err
		}
	}
	group := make(map[string]any, len(object.fields))
	for _, field := range object.fields {
		group[field.Key] = rawFieldValue(field)
	}
	a.values = append(a.values, group)
	return nil
}
func (a *recordingArray) AppendReflected(v interface{}) error {
	a.values = append(a.values, v)
	return nil
}

var _ zapcore.ArrayEncoder = (*recordingArray)(nil)

func rawFieldValue(field zapcore.Field) any {
	switch field.Type {
	case zapcore.StringType, zapcore.ByteStringType:
		return field.String
	case zapcore.BoolType:
		return field.Integer != 0
	case zapcore.Float64Type:
		return math.Float64frombits(uint64(field.Integer)) //nolint:gosec // Integer holds the float bits
	case zapcore.Float32Type:
		return math.Float32frombits(uint32(field.Integer)) //nolint:gosec // Integer holds the float bits
	case zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type, zapcore.UintptrType:
		return uint64(field.Integer) //nolint:gosec // Integer holds the unsigned value
	case zapcore.ObjectMarshalerType, zapcore.InlineMarshalerType:
		if marshaler, ok := field.Interface.(zapcore.ObjectMarshaler); ok && marshaler != nil {
			object := &recordingEncoder{}
			if err := marshaler.MarshalLogObject(object); err == nil {
				group := make(map[string]any, len(object.fields))
				for _, member := range object.fields {
					group[member.Key] = rawFieldValue(member)
				}
				return group
			}
		}
		return nil
	default:
		if field.Integer != 0 {
			return field.Integer
		}
		return field.Interface
	}
}
