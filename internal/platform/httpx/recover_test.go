package httpx_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/logging/logtest"
)

func ginEngine(middleware gin.HandlerFunc, handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(middleware)
	engine.GET("/x", handler)
	engine.GET("/dashboard/charges", handler)
	return engine
}

func TestRecoverLogsTheFailedRequest(t *testing.T) {
	capture := logtest.Start(t)
	traceID := func(context.Context) string { return "trace-1" }
	handler := ginEngine(httpx.Recover(logging.New("http.recover"), traceID), func(*gin.Context) {
		panic(errors.New("lookup of canary@example.com failed"))
	})

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/dashboard/charges?month=202601", nil))

	assert.Equal(t, http.StatusInternalServerError, recorder.Code, "status %d", recorder.Code)
	entries := capture.Find(t, "Request failed")
	require.Equal(t, 1, len(entries), "log: %s", capture.String())
	entry := entries[0]
	assert.Equal(t, "error", entry["level"], "entry: %v", entry)
	assert.Equal(t, "http.recover", entry["logger"], "entry: %v", entry)
	assert.Equal(t, "/dashboard/charges", entry["path"], "entry: %v", entry)
	assert.Equal(t, "trace-1", entry["trace_id"], "entry: %v", entry)
	digest, _ := entry["digest"].(string)
	assert.True(t, regexp.MustCompile(`^[0-9a-f]{10}$`).MatchString(digest), "digest: %v", entry["digest"])
	message := entry["error"].(map[string]any)["message"]
	assert.Equal(t, "lookup of [redacted-email] failed", message, "error: %v", entry["error"])
}

func TestRecoverWithoutTracingAndWithNonErrors(t *testing.T) {
	capture := logtest.Start(t)
	handler := ginEngine(httpx.Recover(logging.New("http.recover"), nil), func(c *gin.Context) {
		c.Writer.WriteHeader(http.StatusAccepted)
		panic("plain value")
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/x", nil))

	entry := capture.Find(t, "Request failed")[0]
	_, has := entry["trace_id"]
	assert.False(t, has, "entry %v, status %d", entry, recorder.Code)
	assert.Equal(t, http.StatusAccepted, recorder.Code, "entry %v, status %d", entry, recorder.Code)
}

func TestRecoverAbortsSilentlyWhenTheClientGoesAway(t *testing.T) {
	capture := logtest.Start(t)
	handler := ginEngine(httpx.Recover(logging.New("http.recover"), nil), func(*gin.Context) {
		panic(context.Canceled)
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/x", nil))

	assert.Equal(t, http.StatusOK, recorder.Code, "status %d, body %q; want nothing written", recorder.Code, recorder.Body.String())
	assert.Equal(t, 0, recorder.Body.Len(), "status %d, body %q; want nothing written", recorder.Code, recorder.Body.String())
	entries := capture.Find(t, "Request failed")
	assert.Equal(t, 0, len(entries), "a client disconnect must not log a failure: %v", entries)
}

func TestServeShutsDownGracefully(t *testing.T) {
	logtest.Start(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(started)
		time.Sleep(200 * time.Millisecond)
		_, _ = w.Write([]byte("done"))
	})

	served := make(chan error, 1)
	go func() { served <- httpx.ServeListener(ctx, listener, handler, logging.New("server")) }()

	body := make(chan string, 1)
	go func() {
		response, err := http.Get("http://" + listener.Addr().String() + "/")
		if err != nil {
			body <- err.Error()
			return
		}
		defer response.Body.Close()
		buf := make([]byte, 16)
		n, _ := response.Body.Read(buf)
		body <- string(buf[:n])
	}()

	<-started
	cancel()
	got := <-body
	assert.Equal(t, "done", got, "the request in flight must finish: %q", got)
	err = <-served
	assert.NoError(t, err, "Serve: %v", err)
}
