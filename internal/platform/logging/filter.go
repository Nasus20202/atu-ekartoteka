package logging

import (
	"bytes"
	"context"
	"encoding/json"
	"sort"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

const (
	errorKey      = "error"
	errKey        = "err"
	isoTimeLayout = "2006-01-02T15:04:05.000Z"
	// Fields are censored at the top level (depth 0) and one level below.
	maxCensorDepth = 1
)

// censoredFields must never reach a log line, at the top level or one level
// below it. This is a backstop for a mistake that slips past review.
var censoredFields = map[string]bool{
	"email": true, "to": true, "name": true, "password": true, "token": true,
}

// splitContext pulls a context.Context field (the otelzap correlation field
func splitContext(fields []zapcore.Field) ([]zapcore.Field, context.Context) {
	var ctx context.Context
	clean := make([]zapcore.Field, 0, len(fields))
	for _, field := range fields {
		if value, ok := field.Interface.(context.Context); ok {
			if value != nil {
				ctx = value
			}
			continue
		}
		clean = append(clean, field)
	}
	return clean, ctx
}

// filterFields turns fields into what may be written: censored fields are
// replaced, errors are serialized and objects become nested fields, so the
func filterFields(fields []zapcore.Field, depth int) []zapcore.Field {
	if len(fields) == 0 {
		return nil
	}
	filtered := make([]zapcore.Field, 0, len(fields))
	for _, field := range fields {
		filtered = append(filtered, filterField(field, depth))
	}
	return filtered
}

func filterField(field zapcore.Field, depth int) zapcore.Field {
	if depth == 0 && (field.Key == errorKey || field.Key == errKey) {
		return serializedErrorField(field)
	}
	if depth <= maxCensorDepth && censoredFields[field.Key] {
		return zap.String(field.Key, RedactedValue)
	}

	switch field.Type {
	case zapcore.ErrorType:
		return serializedErrorField(field)
	case zapcore.TimeType:
		return zap.String(field.Key, time.Unix(0, field.Integer).UTC().Format(isoTimeLayout))
	case zapcore.TimeFullType:
		if moment, ok := field.Interface.(time.Time); ok {
			return zap.String(field.Key, moment.UTC().Format(isoTimeLayout))
		}
	case zapcore.ReflectType:
		if _, ok := field.Interface.(error); ok {
			return serializedErrorField(field)
		}
		if _, isContext := field.Interface.(context.Context); isContext {
			return zap.Skip()
		}
		return reflectField(field, depth)
	case zapcore.ObjectMarshalerType:
		return objectField(field, depth+1)
	case zapcore.InlineMarshalerType:
		if marshaler, ok := field.Interface.(zapcore.ObjectMarshaler); ok && marshaler != nil {
			recorded := &recordingEncoder{}
			if err := marshaler.MarshalLogObject(recorded); err == nil {
				return zap.Inline(zap.DictObject(filterFields(recorded.fields, depth)...))
			}
		}
	}
	// Array marshalers, namespaces and the primitive types pass through as
	return field
}

func objectField(field zapcore.Field, depth int) zapcore.Field {
	marshaler, ok := field.Interface.(zapcore.ObjectMarshaler)
	if !ok || marshaler == nil {
		return field
	}
	recorded := &recordingEncoder{}
	if err := marshaler.MarshalLogObject(recorded); err != nil {
		return zap.String(field.Key, "[unserializable]")
	}
	return zap.Object(field.Key, zap.DictObject(filterFields(recorded.fields, depth)...))
}

// serializedErrorField reduces an error (or a non-error logged under the
// error key) to its name, optional code and redacted, truncated message.
func serializedErrorField(field zapcore.Field) zapcore.Field {
	var serialized SerializedError
	if err, ok := field.Interface.(error); ok && err != nil {
		serialized = SerializeError(err)
	} else {
		serialized = serializeNonError(fieldJSValue(field))
	}

	// The serialized members are written as they are: the error type name is
	// not personal data, so the censoring of "name" does not apply here.
	members := []zapcore.Field{zap.String("name", serialized.Name)}
	if serialized.Code != "" {
		members = append(members, zap.String("code", serialized.Code))
	}
	members = append(members, zap.String("message", serialized.Message))
	return zap.Dict(field.Key, members...)
}

func fieldJSValue(field zapcore.Field) any {
	switch field.Type {
	case zapcore.StringType, zapcore.ByteStringType:
		return field.String
	case zapcore.BoolType:
		return field.Integer != 0
	case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type,
		zapcore.Uint64Type, zapcore.Uint32Type, zapcore.Uint16Type, zapcore.Uint8Type,
		zapcore.UintptrType, zapcore.Float64Type, zapcore.Float32Type:
		return 0
	default:
		return field.Interface
	}
}

// reflectField rewrites a reflected object into nested fields so censored
// keys one level below are replaced, as sanitize did for slog groups and
// plain objects. Non-objects (arrays, primitives) pass through unchanged.
func reflectField(field zapcore.Field, depth int) zapcore.Field {
	if field.Interface == nil {
		return field
	}
	if _, ok := field.Interface.(json.RawMessage); ok {
		return field
	}
	encoded, err := json.Marshal(field.Interface)
	if err != nil {
		return zap.String(field.Key, "[unserializable]")
	}
	var object map[string]json.RawMessage
	if json.Unmarshal(encoded, &object) != nil || object == nil {
		return field
	}

	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	members := make([]zapcore.Field, 0, len(keys))
	for _, key := range keys {
		members = append(members, filterField(decodedField(key, object[key]), depth+1))
	}
	return zap.Dict(field.Key, members...)
}

func decodedField(key string, raw json.RawMessage) zapcore.Field {
	var value any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return zap.Reflect(key, raw)
	}
	switch typed := value.(type) {
	case string:
		return zap.String(key, typed)
	case bool:
		return zap.Bool(key, typed)
	case json.Number:
		if number, err := typed.Int64(); err == nil {
			return zap.Int64(key, number)
		}
		if number, err := typed.Float64(); err == nil {
			return zap.Float64(key, number)
		}
		return zap.String(key, typed.String())
	case nil:
		return zap.Reflect(key, nil)
	default:
		return zap.Reflect(key, typed)
	}
}
