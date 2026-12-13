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

	if recorder.Code != http.StatusInternalServerError {
		t.Errorf("status %d", recorder.Code)
	}
	entries := capture.Find(t, "Request failed")
	if len(entries) != 1 {
		t.Fatalf("log: %s", capture.String())
	}
	entry := entries[0]
	if entry["level"] != "error" || entry["logger"] != "http.recover" || entry["path"] != "/dashboard/charges" || entry["trace_id"] != "trace-1" {
		t.Errorf("entry: %v", entry)
	}
	if digest, _ := entry["digest"].(string); !regexp.MustCompile(`^[0-9a-f]{10}$`).MatchString(digest) {
		t.Errorf("digest: %v", entry["digest"])
	}
	if message := entry["error"].(map[string]any)["message"]; message != "lookup of [redacted-email] failed" {
		t.Errorf("error: %v", entry["error"])
	}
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
	if _, has := entry["trace_id"]; has || recorder.Code != http.StatusAccepted {
		t.Errorf("entry %v, status %d", entry, recorder.Code)
	}
}

func TestRecoverAbortsSilentlyWhenTheClientGoesAway(t *testing.T) {
	capture := logtest.Start(t)
	handler := ginEngine(httpx.Recover(logging.New("http.recover"), nil), func(*gin.Context) {
		panic(context.Canceled)
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest("GET", "/x", nil))

	if recorder.Code != http.StatusOK || recorder.Body.Len() != 0 {
		t.Errorf("status %d, body %q; want nothing written", recorder.Code, recorder.Body.String())
	}
	if entries := capture.Find(t, "Request failed"); len(entries) != 0 {
		t.Errorf("a client disconnect must not log a failure: %v", entries)
	}
}

func TestServeShutsDownGracefully(t *testing.T) {
	logtest.Start(t)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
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
	if got := <-body; got != "done" {
		t.Errorf("the request in flight must finish: %q", got)
	}
	if err := <-served; err != nil {
		t.Errorf("Serve: %v", err)
	}
}
