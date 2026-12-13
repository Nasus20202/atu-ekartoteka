package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	"github.com/nasus20202/atu-ekartoteka/internal/shared/usecase"
)

const (
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"

	// DefaultMaxBodyBytes limits a JSON request body unless the route asks
	// for more.
	DefaultMaxBodyBytes int64 = 1 << 20
)

// Stable error codes of every error response; the SPA maps them to Polish.
const (
	CodeInvalid            = "invalid"
	CodeNotFound           = "not-found"
	CodeFailed             = "failed"
	CodeUnauthenticated    = "unauthenticated"
	CodeForbidden          = "forbidden"
	CodePasswordChange     = "password-change-required"
	CodeInvalidCredentials = "invalid-credentials" //nolint:gosec // stable error code name, not a credential
	CodeValidation         = "validation"
)

// ErrorCodes lists every stable error code.
var ErrorCodes = []string{
	CodeInvalid, CodeNotFound, CodeFailed, CodeUnauthenticated,
	CodeForbidden, CodePasswordChange, CodeInvalidCredentials, CodeValidation,
}

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// WriteJSON writes the value the way NextResponse.json did: compact, without
// HTML escaping or a trailing newline.
func WriteJSON(w http.ResponseWriter, status int, value any) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set(contentTypeHeader, contentTypeJSON)
	w.WriteHeader(status)
	_, _ = w.Write(bytes.TrimSuffix(buf.Bytes(), []byte("\n"))) // nosemgrep: go.lang.security.audit.xss.no-direct-write-to-responsewriter.no-direct-write-to-responsewriter -- JSON encoded with Content-Type application/json, no HTML rendering
}

// codeForStatus is the stable code for a status when the caller did not pick one.
func codeForStatus(status int) string {
	switch status {
	case http.StatusBadRequest:
		return CodeInvalid
	case http.StatusUnauthorized:
		return CodeUnauthenticated
	case http.StatusForbidden:
		return CodeForbidden
	case http.StatusNotFound:
		return CodeNotFound
	default:
		return CodeFailed
	}
}

// WriteError writes the one error shape: {"code": ..., "message": ...}.
func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, errorBody{Code: codeForStatus(status), Message: message})
}

// WriteErrorCode writes the error shape with an explicit code.
func WriteErrorCode(w http.ResponseWriter, status int, message, code string) {
	WriteJSON(w, status, errorBody{Code: code, Message: message})
}

var resultStatus = map[usecase.Code]int{
	usecase.CodeInvalid:  http.StatusBadRequest,
	usecase.CodeNotFound: http.StatusNotFound,
	usecase.CodeFailed:   http.StatusInternalServerError,
}

// WriteResult maps a use case result to a response: the data with 200, or
// the error shape with 400 (invalid), 404 (not-found) or 500 (failed).
func WriteResult[T any](w http.ResponseWriter, result usecase.Result[T]) {
	if result.OK {
		WriteJSON(w, http.StatusOK, result.Data)
		return
	}
	status, known := resultStatus[result.Code]
	if !known {
		status = http.StatusInternalServerError
	}
	WriteErrorCode(w, status, result.Message, string(result.Code))
}

// BindJSON decodes the JSON body of c into dst with Gin binding
// (ShouldBindJSON) after bounding the body size with MaxBytesReader.
// On failure it writes the shared error shape: 413 when the body is
// too large, 422 with a fields map for type and binding validation
// errors, 400 for malformed JSON. It reports false then.
func BindJSON(c *gin.Context, dst any) bool {
	return BindJSONLimit(c, dst, DefaultMaxBodyBytes)
}

// BindJSONLimit is BindJSON with an explicit body size limit.
func BindJSONLimit(c *gin.Context, dst any, limit int64) bool {
	if err := bindJSONValue(c, dst, limit); err != nil {
		writeBindingError(c, dst, err)
		return false
	}
	return true
}

// BindJSONValue is BindJSON without writing a response, for handlers
// whose refusal must stay indistinguishable (login).
func BindJSONValue(c *gin.Context, dst any) error {
	return bindJSONValue(c, dst, DefaultMaxBodyBytes)
}

// BindJSONValueLimit is BindJSONValue with an explicit body size limit.
func BindJSONValueLimit(c *gin.Context, dst any, limit int64) error {
	return bindJSONValue(c, dst, limit)
}

func bindJSONValue(c *gin.Context, dst any, limit int64) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
	return c.ShouldBindJSON(dst)
}

func writeBindingError(c *gin.Context, dst any, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteError(c.Writer, http.StatusRequestEntityTooLarge, "Request body too large")
		return
	}
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) && len(validationErrs) > 0 {
		fields := make(map[string]string, len(validationErrs))
		for _, fieldErr := range validationErrs {
			fields[jsonFieldPath(dst, fieldErr.Field())] = fieldErr.Tag()
		}
		first := validationErrs[0]
		WriteJSON(c.Writer, http.StatusUnprocessableEntity, errorBody{
			Code: CodeValidation, Message: first.Field() + ": " + first.Tag(), Fields: fields,
		})
		return
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		WriteJSON(c.Writer, http.StatusUnprocessableEntity, errorBody{
			Code:    CodeValidation,
			Message: typeErr.Field + ": invalid type",
			Fields:  map[string]string{jsonFieldPath(dst, typeErr.Field): "invalid type"},
		})
		return
	}
	WriteErrorCode(c.Writer, http.StatusBadRequest, "Invalid request body", CodeValidation)
}

// jsonFieldPath maps a validator struct path ("Name", "Address.Street")
// to JSON names using the destination type's json tags.
func jsonFieldPath(dst any, path string) string {
	t := reflect.TypeOf(dst)
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	segments := strings.Split(path, ".")
	for i, segment := range segments {
		if t == nil || t.Kind() != reflect.Struct {
			break
		}
		field, found := t.FieldByName(segment) // nosemgrep: go.lang.security.audit.unsafe-reflect-by-name.unsafe-reflect-by-name -- segment is a validator struct path from our own DTO types
		if !found {
			break
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			segments[i] = name
		}
		t = field.Type
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}
	return strings.Join(segments, ".")
}
