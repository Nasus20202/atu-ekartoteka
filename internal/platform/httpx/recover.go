package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
)

const digestBytes = 5

// TraceIDFunc returns the trace ID of the active span, or "" when tracing is
// disabled. Telemetry provides it.
type TraceIDFunc func(ctx context.Context) string

// Recover turns a panic into a 500 response and logs the failed request the
// way recovered panics were logged: logger http.recover, message "Request failed",
// with a digest, the path without its query, the error and the trace ID.
func Recover(logger *zap.Logger, traceID TraceIDFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		tracker := &trackedWriter{ResponseWriter: c.Writer}
		c.Writer = tracker
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			if err, ok := recovered.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(recovered)
			}

			r := c.Request
			if errors.Is(asError(recovered), context.Canceled) {
				// The client went away (rapid navigation aborting in-flight
				// requests): there is nobody to answer, and a 500 header on
				// the dead connection only turns the abort into a failed
				// navigation in browsers that reuse it. Abort silently.
				c.Abort()
				return
			}
			fields := []zap.Field{zap.String("digest", newDigest()), zap.String("path", r.URL.Path), zap.Error(asError(recovered))}
			if traceID != nil {
				if id := traceID(r.Context()); id != "" {
					fields = append(fields, zap.String("trace_id", id))
				}
			}
			logging.FromContext(r.Context(), logger).Error("Request failed", fields...)

			if !tracker.wrote && !c.Writer.Written() {
				c.Writer.WriteHeader(http.StatusInternalServerError)
			}
			c.Abort()
		}()
		c.Next()
	}
}

func asError(recovered any) error {
	if err, ok := recovered.(error); ok {
		return err
	}
	return fmt.Errorf("%v", recovered)
}

// trackedWriter records whether any part of the response was written, as
// the net/http tracker did; Gin's own Written only counts body bytes, so an
// explicit WriteHeader(202) before a panic would be lost without it.
type trackedWriter struct {
	gin.ResponseWriter
	wrote bool
}

func (t *trackedWriter) WriteHeader(status int) {
	t.wrote = true
	t.ResponseWriter.WriteHeader(status)
}

func (t *trackedWriter) Write(data []byte) (int, error) {
	t.wrote = true
	return t.ResponseWriter.Write(data)
}

func (t *trackedWriter) WriteHeaderNow() {
	t.wrote = true
	t.ResponseWriter.WriteHeaderNow()
}

// Unwrap lets http.ResponseController reach the underlying writer.
func (t *trackedWriter) Unwrap() http.ResponseWriter {
	return t.ResponseWriter
}

func newDigest() string {
	var raw [digestBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return ""
	}
	return hex.EncodeToString(raw[:])
}
