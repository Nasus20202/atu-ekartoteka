// Package usecase holds the outcome type every use case returns.
package usecase

// Code names why a use case did nothing.
type Code string

// Failure codes of a use case.
const (
	CodeInvalid  Code = "invalid"
	CodeNotFound Code = "not-found"
	CodeFailed   Code = "failed"
)

// Result is the outcome of a use case; the HTTP layer maps it to a response.
type Result[T any] struct {
	OK      bool
	Data    T
	Code    Code
	Message string
}

// Ok is a successful result carrying data.
func Ok[T any](data T) Result[T] {
	return Result[T]{OK: true, Data: data}
}

// Invalid reports input the use case refused.
func Invalid[T any](message string) Result[T] {
	return Result[T]{Code: CodeInvalid, Message: message}
}

// NotFound reports a missing record.
func NotFound[T any](message string) Result[T] {
	return Result[T]{Code: CodeNotFound, Message: message}
}

// Failed reports an unexpected failure.
func Failed[T any](message string) Result[T] {
	return Result[T]{Code: CodeFailed, Message: message}
}

// Failure converts a failed result to another data type.
func Failure[T, U any](result Result[U]) Result[T] {
	return Result[T]{Code: result.Code, Message: result.Message}
}
