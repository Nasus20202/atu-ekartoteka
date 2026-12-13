package logging

import (
	"errors"
	"regexp"
)

var emailPattern = regexp.MustCompile(`[A-Za-z0-9._%+'-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

// Replacements written instead of personal data.
const (
	RedactedEmail = "[redacted-email]"
	RedactedValue = "[redacted]"
)

// RedactEmails replaces every e-mail address in the text.
func RedactEmails(text string) string {
	return emailPattern.ReplaceAllString(text, RedactedEmail)
}

const (
	maxMessageLength = 300
	defaultErrorName = "Error"
	nonErrorName     = "NonError"
	databaseErrName  = "DatabaseError"
)

// SerializedError is an error reduced to fields that cannot carry personal data.
type SerializedError struct {
	Name    string
	Code    string
	Message string
}

// Named lets an error choose the name it is logged under.
type Named interface{ ErrorName() string }

// Coded lets an error expose a code, as platform errors do.
type Coded interface{ ErrorCode() string }

// sqlStater is implemented by PostgreSQL errors (pgconn.PgError).
type sqlStater interface{ SQLState() string }

// SerializeError reduces an error to its name, code and a redacted, truncated
// message. A database error keeps only its name and SQLSTATE, because the
// driver message can echo the failed statement's values.
func SerializeError(err error) SerializedError {
	var state sqlStater
	if errors.As(err, &state) {
		return SerializedError{Name: databaseErrName, Code: state.SQLState(), Message: databaseErrName}
	}

	result := SerializedError{Name: defaultErrorName, Message: truncate(RedactEmails(err.Error()))}
	var named Named
	if errors.As(err, &named) {
		result.Name = named.ErrorName()
	}
	var coded Coded
	if errors.As(err, &coded) {
		result.Code = coded.ErrorCode()
	}
	return result
}

// serializeNonError describes a value logged as an error that is not one,
// without exposing the value: the message is its type name.
func serializeNonError(value any) SerializedError {
	return SerializedError{Name: nonErrorName, Message: valueTypeName(value)}
}

func valueTypeName(value any) string {
	switch value.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return "number"
	default:
		return "object"
	}
}

// truncate cuts the text at maxMessageLength runes.
func truncate(text string) string {
	runes := []rune(text)
	if len(runes) <= maxMessageLength {
		return text
	}
	return string(runes[:maxMessageLength]) + "…"
}
