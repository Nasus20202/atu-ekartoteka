package telemetry

import "github.com/gin-gonic/gin"

// statusWriter lets otelhttp see the status a request is answered with.
// Handlers write to gin's writer, so the writer otelhttp wraps would only
// ever see an implicit 200: before the first byte (or at the end, for an
// answer without a body) the status gin holds is passed through the traced
// writer, which records it for the span and the request metric.
type statusWriter struct {
	gin.ResponseWriter
	traced interface {
		WriteHeader(int)
		Write([]byte) (int, error)
	}
	committed bool
}

func (w *statusWriter) commit() {
	if w.committed {
		return
	}
	w.committed = true
	w.traced.WriteHeader(w.Status())
}

func (w *statusWriter) Write(data []byte) (int, error) {
	w.commit()
	return w.traced.Write(data)
}

func (w *statusWriter) WriteString(data string) (int, error) {
	w.commit()
	return w.traced.Write([]byte(data))
}

func (w *statusWriter) WriteHeaderNow() {
	w.commit()
	w.ResponseWriter.WriteHeaderNow()
}

func (w *statusWriter) Flush() {
	w.commit()
	w.ResponseWriter.Flush()
}
