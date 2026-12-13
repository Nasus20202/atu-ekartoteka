package httpx_test

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx"
	"github.com/nasus20202/atu-ekartoteka/internal/platform/httpx/httpxtest"
)

func gzipEngine(handler gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	engine.Use(httpx.Gzip())
	engine.Handle(http.MethodGet, "/x", handler)
	engine.Handle(http.MethodHead, "/x", handler)
	return engine
}

func gzipCall(engine *gin.Engine, method string, headers map[string]string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/x", nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	engine.ServeHTTP(recorder, request)
	return recorder
}

func gunzip(t *testing.T, body string) string {
	t.Helper()
	reader, err := gzip.NewReader(strings.NewReader(body))
	if err != nil {
		t.Fatalf("gunzip: %v", err)
	}
	decoded, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read gzipped body: %v", err)
	}
	return string(decoded)
}

func bigBody(c *gin.Context) {
	c.Writer.Header().Set("Content-Type", "application/json")
	c.JSON(http.StatusOK, map[string]string{"data": strings.Repeat("x", 4096)})
}

func TestGzipNegotiated(t *testing.T) {
	engine := gzipEngine(bigBody)
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, body prefix %q", got, recorder.Body.String()[:min(16, recorder.Body.Len())])
	}
	if got := recorder.Header().Get("Content-Length"); got != "" && got != strconv.Itoa(recorder.Body.Len()) {
		t.Errorf("Content-Length %q must match the gzipped body length %d", got, recorder.Body.Len())
	}
	if got := recorder.Header().Get("Vary"); !strings.Contains(got, "Accept-Encoding") {
		t.Errorf("Vary = %q, want Accept-Encoding", got)
	}
	if decoded := gunzip(t, recorder.Body.String()); !strings.Contains(decoded, strings.Repeat("x", 4096)) {
		t.Error("gunzipped body does not hold the payload")
	}
	if recorder.Body.Len() >= 4096 {
		t.Errorf("gzipped body (%d bytes) is not smaller than the payload", recorder.Body.Len())
	}
}

func TestGzipNotNegotiated(t *testing.T) {
	engine := gzipEngine(bigBody)
	for name, headers := range map[string]map[string]string{
		"absent":         {},
		"br only":        {"Accept-Encoding": "br"},
		"gzip refused":   {"Accept-Encoding": "gzip;q=0"},
		"gzip zero star": {"Accept-Encoding": "br, *;q=0.5, gzip;q=0"},
	} {
		recorder := gzipCall(engine, "GET", headers)
		if got := recorder.Header().Get("Content-Encoding"); got != "" {
			t.Errorf("%s: Content-Encoding = %q, want identity", name, got)
		}
		if !strings.Contains(recorder.Body.String(), strings.Repeat("x", 4096)) {
			t.Errorf("%s: identity body lost", name)
		}
	}
}

func TestGzipStarAndPartialQ(t *testing.T) {
	engine := gzipEngine(bigBody)
	for _, value := range []string{"*", "br, gzip;q=0.5"} {
		recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": value})
		if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
			t.Errorf("Accept-Encoding %q: Content-Encoding = %q, want gzip", value, got)
		}
	}
}

func TestGzipSmallBodyStaysIdentity(t *testing.T) {
	engine := gzipEngine(func(c *gin.Context) {
		c.JSON(http.StatusOK, map[string]string{"ok": "yes"})
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("small body Content-Encoding = %q", got)
	}
	if !httpxtest.JSONEqual(recorder.Body.String(), `{"ok":"yes"}`) {
		t.Errorf("body = %q", recorder.Body.String())
	}
}

func TestGzipSkipsRangeHeadAndNoBodyStatuses(t *testing.T) {
	engine := gzipEngine(bigBody)
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-99"})
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Range request Content-Encoding = %q, want identity so ServeFile can answer 206", got)
	}
	recorder = gzipCall(engine, "HEAD", map[string]string{"Accept-Encoding": "gzip"})
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("HEAD Content-Encoding = %q", got)
	}

	for _, status := range []int{http.StatusNoContent, http.StatusNotModified} {
		statusEngine := gzipEngine(func(c *gin.Context) {
			c.Writer.WriteHeader(status)
		})
		recorder = gzipCall(statusEngine, "GET", map[string]string{"Accept-Encoding": "gzip"})
		if recorder.Code != status {
			t.Errorf("status = %d, want %d", recorder.Code, status)
		}
		if recorder.Body.Len() != 0 {
			t.Errorf("status %d body = %q, want empty", status, recorder.Body.String())
		}
	}
}

func TestGzipSkipsAlreadyEncoded(t *testing.T) {
	engine := gzipEngine(func(c *gin.Context) {
		c.Writer.Header().Set("Content-Encoding", "br")
		c.Writer.Header().Set("ETag", `"strong"`)
		_, _ = c.Writer.Write([]byte(strings.Repeat("x", 4096)))
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	// The middleware strips its own gzip markers for an already-encoded
	// response; the body itself must pass through unprocessed.
	if got := recorder.Header().Get("Content-Encoding"); got == "gzip" {
		t.Fatalf("already-encoded body was gzipped again")
	}
	if recorder.Body.String() != strings.Repeat("x", 4096) {
		t.Error("already-encoded body was re-processed")
	}
}

func TestGzipLeavesHandlerETagAlone(t *testing.T) {
	engine := gzipEngine(func(c *gin.Context) {
		c.Writer.Header().Set("ETag", `"abc123"`)
		_, _ = c.Writer.Write([]byte(strings.Repeat("x", 4096)))
	})
	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	if got := recorder.Header().Get("ETag"); got != `"abc123"` {
		t.Errorf("ETag = %q, want the handler's strong tag unchanged", got)
	}
}

func TestGzipServeFileRangeAndCompression(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "asset.js")
	content := strings.Repeat("console.log('hello');\n", 300)
	if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	engine := gzipEngine(func(c *gin.Context) {
		http.ServeFile(c.Writer, c.Request, file)
	})

	recorder := gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip"})
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("static file Content-Encoding = %q", got)
	}
	if decoded := gunzip(t, recorder.Body.String()); decoded != content {
		t.Error("static file did not round-trip through gzip")
	}

	recorder = gzipCall(engine, "GET", map[string]string{"Accept-Encoding": "gzip", "Range": "bytes=0-9"})
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Fatalf("range Content-Encoding = %q, want identity", got)
	}
	if recorder.Code != http.StatusPartialContent || recorder.Body.String() != content[:10] {
		t.Errorf("range answer: %d %q", recorder.Code, recorder.Body.String())
	}
}
